// Command worker runs the asynq translation, polish and push worker, the
// compensating sweep and the cleanup round (account deletion, retention).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"

	"github.com/jinheng0301/petbridge/internal/bootstrap"
	"github.com/jinheng0301/petbridge/internal/config"
	"github.com/jinheng0301/petbridge/internal/platform/aistore"
	"github.com/jinheng0301/petbridge/internal/platform/buildinfo"
	"github.com/jinheng0301/petbridge/internal/platform/db"
	"github.com/jinheng0301/petbridge/internal/platform/errreport"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
	"github.com/jinheng0301/petbridge/internal/platform/logid"
	"github.com/jinheng0301/petbridge/internal/platform/metrics"
	"github.com/jinheng0301/petbridge/internal/platform/pushstore"
	"github.com/jinheng0301/petbridge/internal/platform/queue"
	"github.com/jinheng0301/petbridge/internal/platform/realtime"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/platform/safego"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
	"github.com/jinheng0301/petbridge/internal/task"
	"github.com/jinheng0301/petbridge/pkg/fcm"
)

func main() {
	cfg, err := config.LoadFromProcess()
	if err != nil {
		var ve *config.ValidationError
		if errors.As(err, &ve) {
			fmt.Fprintln(os.Stderr, "invalid configuration:")
			for _, p := range ve.Problems {
				fmt.Fprintln(os.Stderr, "  -", p)
			}
		} else {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}

	// ERROR logs and recovered panics also go to Sentry when SENTRY_DSN is set (B8a spec 5.5).
	release := buildinfo.Revision()
	stopReports, err := errreport.Init(cfg.SentryDSN, cfg.SentryEnvironment, release, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "invalid SENTRY_DSN:", err)
		os.Exit(1)
	}
	defer stopReports()
	hashID := logid.New(cfg.JWTSigningKey)
	log := slog.New(errreport.Handler(logger.NewHashed(cfg.LogLevel, os.Stdout, hashID).Handler(), hashID))
	slog.SetDefault(log) // services that log through slog.Default() also hash user ids and report errors
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.OpenService(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("database unavailable", "error", err.Error())
		os.Exit(1)
	}
	defer pool.Close()
	// Code newer than its database would answer requests with 500s; stop here instead.
	if err := db.CheckSchema(ctx, cfg.DatabaseURL); err != nil {
		log.Error("database schema check failed", "error", err.Error())
		os.Exit(1)
	}

	rdb, err := pbredis.New(cfg.RedisURL)
	if err != nil {
		log.Error("invalid redis configuration", "error", err.Error())
		os.Exit(1)
	}
	defer rdb.Close()
	// The asynq server needs its own connections (blocking dequeues outlast
	// rdb's 2s read timeout); they are built from rdb's parsed options so the
	// worker and the api's queue always point at the same Redis and DB.
	redisOpt := queue.ServerRedisOpt(rdb)

	// The queue lives in Redis, so wait for it instead of exiting.
	if !waitForRedis(ctx, func(c context.Context) error { return pbredis.Ping(c, rdb) }, log) {
		return // interrupted while waiting
	}

	providers, err := bootstrap.Providers(ctx, cfg)
	if err != nil {
		log.Error("ai providers unavailable", "error", err.Error())
		os.Exit(1)
	}
	rtCfg := service.DefaultRealtimeConfig(cfg.MinAppVersion)
	// The worker never runs the hub, so it has no local connections; events go out through Redis.
	pub := service.NewEventPublisher(realtime.NewBus(rdb, "ws:events", ""), service.NewHub(rtCfg),
		newFallbackLogger(log, "redis unavailable, realtime events delivered locally", 30*time.Second, time.Now))
	pub.SetLogger(log)

	cache := aistore.NewCache(rdb)
	meter := aistore.NewCostMeter(rdb,
		newFallbackLogger(log, "redis unavailable, ai cost meter uses local counters", 30*time.Second, time.Now))
	gw := service.NewAIGateway(providers, cache, meter, service.GatewayConfig{
		TranslateTimeout:  service.DefaultTranslateTimeout,
		PolishTimeout:     service.DefaultPolishTimeout,
		MaxConcurrent:     16,
		DailyBudgetMicros: cfg.AIDailyBudgetMicros,
		ZeroCost:          bootstrap.ZeroCost(cfg),
		Prices:            bootstrap.Prices(cfg),
		OnCall:            metrics.ObserveAI,
	}, time.Now, log)

	store := repository.NewMessageRepo(pool)
	mod, err := service.LoadModerator()
	if err != nil {
		log.Error("moderation word lists unavailable", "error", err.Error())
		os.Exit(1)
	}
	members := repository.NewRoomMemberRepo(pool)
	usage := repository.NewAIUsageRepo(pool)
	q := queue.New(rdb) // shares rdb's fail-fast timeouts; rdb is closed above
	flags := repository.NewModFlagRepo(pool)
	blocks := repository.NewBlockRepo(pool)
	translation := service.NewTranslationService(store, members, gw, mod, pub, time.Now, log).
		WithUsage(usage).WithPolishQueue(q).WithModFlags(flags).WithBlocks(blocks)
	polish := service.NewPolishService(store, members, gw, mod, usage, pub, time.Now, log).
		WithModFlags(flags).WithBlocks(blocks)
	sweep := service.NewSweepService(store, q, time.Now, log).WithPolish(q, polish.GiveUp)

	// Push: FCM when credentials are configured, otherwise pushes are only logged (B7a spec 7.3).
	var sender fcm.Sender
	if cfg.FCMCredentialsFile == "" {
		if cfg.AppEnv == "production" {
			log.Warn("FCM_CREDENTIALS_FILE is empty: pushes are only logged")
		}
		sender = fcm.NewLogSender(log)
	} else if sender, err = fcm.NewFromFile(ctx, cfg.FCMCredentialsFile, cfg.FCMEndpoint); err != nil {
		log.Error("fcm credentials unusable", "error", err.Error())
		os.Exit(1)
	}
	pushes := service.NewPushService(repository.NewUserRepo(pool), members, repository.NewCheckinRepo(pool),
		realtime.NewPresenceStore(rdb, "", rtCfg.PresenceTTL), pushstore.New(rdb, ""), repository.NewDeviceRepo(pool),
		sender, func(kind, result string) { metrics.Push.WithLabelValues(kind, result).Inc() }, time.Now, log)

	// Account deletion and retention (B7b spec 8–10): the same services the api
	// uses, so leaving, dissolving and check-ins publish and push as usual.
	users := repository.NewUserRepo(pool)
	rooms := repository.NewRoomRepo(pool)
	txm := repository.NewTxManager(pool)
	retryTx := service.RetryTx{Inner: txm, Retryable: repository.IsRetryableTxError}
	notifier := service.NewPushDispatcher(users, blocks, q, pushstore.New(rdb, ""), time.Now, log).
		WithInbox(repository.NewInboxRepo(pool), repository.NewReactionRepo(pool), pub)
	manage := service.NewManageService(users, rooms, members, repository.NewInviteCodeRepo(pool),
		repository.NewBanRepo(pool), retryTx, pub, service.ManageConfig{
			CodeTTLDays:     cfg.CodeTTLDays,
			RegenDailyLimit: cfg.OwnerRegenDailyLimit,
			LifetimeCap:     cfg.RewardCodeLifetimeCap,
		}, time.Now).WithNotifier(notifier)
	checkin := service.NewCheckinService(retryTx, users, rooms, members, repository.NewCheckinRepo(pool), pub, time.Now).
		WithNotifier(notifier)
	deletion := service.NewDeletionService(txm, users, repository.NewAccountCleanupRepo(pool), time.Now, log).
		WithNotify(rooms, pub, notifier).WithRooms(manage, members, rooms).WithCheckin(checkin)
	retention := service.NewRetentionService(store, flags, time.Now).WithInbox(repository.NewInboxRepo(pool))
	cleanupSteps := []task.CleanupStep{
		{Name: "auto_checkin", Run: deletion.AutoCheckins},
		{Name: "finalize", Run: func(ctx context.Context) (int, error) { return deletion.FinalizeDue(ctx, 100) }},
		{Name: "purge_messages", Run: retention.PurgeMessages},
		{Name: "purge_inbox", Run: retention.PurgeInbox},
		{Name: "purge_mod_flags", Run: retention.PurgeModFlags},
	}

	srv := asynq.NewServer(redisOpt, asynq.Config{
		Concurrency:    cfg.WorkerConcurrency,
		Queues:         map[string]int{queue.QueueTranslate: 6, queue.QueuePush: 4, queue.QueuePolish: 3, "default": 1},
		RetryDelayFunc: queue.RetryDelay,
	})
	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TypeTranslate, task.NewTranslateHandler(translation.Process))
	mux.HandleFunc(queue.TypePolish, task.NewPolishHandler(polish.Process))
	mux.HandleFunc(queue.TypePushSend, task.NewPushHandler(pushes.Send))
	mux.HandleFunc(queue.TypePushWidget, task.NewWidgetHandler(pushes.Widget))

	go safego.Do(log, "metrics", func() { metrics.Serve(ctx, cfg.WorkerMetricsAddr, log) })
	metrics.RegisterPool(pool)
	metrics.RegisterQueue(queue.Sizes(rdb))

	sweepCtx, cancelSweep := context.WithCancel(ctx)
	defer cancelSweep()
	sweepDone := make(chan struct{})
	go func() {
		defer close(sweepDone)
		task.RunSweeper(sweepCtx, 60*time.Second, sweep.Sweep, log)
	}()
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		task.RunCleanup(sweepCtx, 5*time.Minute, cleanupSteps, log)
	}()

	if err := srv.Start(mux); err != nil {
		log.Error("worker failed to start", "error", err.Error())
		os.Exit(1)
	}
	log.Info("worker consuming", "app_env", cfg.AppEnv, "concurrency", cfg.WorkerConcurrency, "release", release, "error_reports", errreport.Enabled())
	<-ctx.Done()
	log.Info("worker shutting down")
	srv.Shutdown() // waits for running tasks
	cancelSweep()
	<-sweepDone   // a sweep may be mid-run; finish before the deferred closes
	<-cleanupDone // likewise a cleanup round
}

// waitForRedis pings every 5s until Redis answers, warning every 30s. It
// returns false when ctx ends first.
func waitForRedis(ctx context.Context, ping func(context.Context) error, log interface {
	Warn(msg string, args ...any)
}) bool {
	err := ping(ctx)
	if err == nil {
		return true
	}
	lastWarn := time.Time{}
	tk := time.NewTicker(5 * time.Second)
	defer tk.Stop()
	for {
		if lastWarn.IsZero() || time.Since(lastWarn) >= 30*time.Second {
			log.Warn("redis unavailable, worker waiting", "error", err.Error())
			lastWarn = time.Now()
		}
		select {
		case <-ctx.Done():
			return false
		case <-tk.C:
		}
		if err = ping(ctx); err == nil {
			return true
		}
	}
}
