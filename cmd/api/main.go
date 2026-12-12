// Command api is the PetBridge HTTP API process.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jinheng0301/petbridge/internal/bootstrap"
	"github.com/jinheng0301/petbridge/internal/config"
	"github.com/jinheng0301/petbridge/internal/handler"
	"github.com/jinheng0301/petbridge/internal/middleware"
	"github.com/jinheng0301/petbridge/internal/platform/aistore"
	"github.com/jinheng0301/petbridge/internal/platform/buildinfo"
	"github.com/jinheng0301/petbridge/internal/platform/db"
	"github.com/jinheng0301/petbridge/internal/platform/emailhash"
	"github.com/jinheng0301/petbridge/internal/platform/errreport"
	"github.com/jinheng0301/petbridge/internal/platform/logger"
	"github.com/jinheng0301/petbridge/internal/platform/logid"
	"github.com/jinheng0301/petbridge/internal/platform/metrics"
	"github.com/jinheng0301/petbridge/internal/platform/pushstore"
	"github.com/jinheng0301/petbridge/internal/platform/queue"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
	"github.com/jinheng0301/petbridge/internal/platform/realtime"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/platform/safego"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/server"
	"github.com/jinheng0301/petbridge/internal/service"
	"github.com/jinheng0301/petbridge/pkg/idtoken"
)

var errCountersFull = errors.New("counter cap reached")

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
	slog.SetDefault(log) // services that log through slog.Default() carry the configured handler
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

	if cfg.RedisAllowPlaintext && cfg.AppEnv != "local" {
		log.Warn("redis traffic is not encrypted (REDIS_ALLOW_PLAINTEXT=true)")
	}

	// Redis is optional at startup: the service degrades instead of failing (TRD 12.2).
	// A malformed URL is a config error and stops startup; only a failed
	// connection degrades. The client is lazy, so it reconnects once Redis is back.
	rdb, err := pbredis.New(cfg.RedisURL)
	if err != nil {
		log.Error("invalid redis configuration", "error", err.Error())
		os.Exit(1)
	}
	defer rdb.Close()
	// Only the api: its callers are users waiting. The worker just retries.
	pbredis.WithBreaker(rdb, func(open bool) {
		log.Warn("redis breaker state change", "open", open)
		metrics.RedisBreakerOpen.Set(0)
		if open {
			metrics.RedisBreakerOpen.Set(1)
		}
	})
	if err := pbredis.Ping(ctx, rdb); err != nil {
		log.Warn("redis unavailable, starting degraded", "error", err.Error())
	}

	health := handler.NewHealthHandler(
		func(c context.Context) error { return db.Ping(c, pool) },
		func(c context.Context) error { return pbredis.Ping(c, rdb) },
	)

	go safego.Do(log, "metrics", func() { metrics.Serve(ctx, cfg.APIMetricsAddr, log) })
	metrics.RegisterPool(pool)

	// repository -> service -> handler
	tx := repository.NewTxManager(pool)
	users := repository.NewUserRepo(pool)
	rooms := repository.NewRoomRepo(pool)
	members := repository.NewRoomMemberRepo(pool)
	codes := repository.NewInviteCodeRepo(pool)
	mod, err := service.LoadModerator()
	if err != nil {
		log.Error("moderation word lists unavailable", "error", err.Error())
		os.Exit(1)
	}
	flags := repository.NewModFlagRepo(pool)
	blocks := repository.NewBlockRepo(pool)
	// Push: committed events are handed to the worker as one job per receiver (B7a spec 6).
	checkins := repository.NewCheckinRepo(pool)
	issuer := service.NewIssuer(cfg.JWTSigningKey, cfg.AccessTokenTTL, time.Now)
	devices := repository.NewDeviceRepo(pool)
	authSvc := service.NewAuthService(users, repository.NewAuthIdentityRepo(pool),
		repository.NewRefreshTokenRepo(pool), tx, issuer, cfg.RefreshTokenTTL).WithDevices(devices)
	userSvc := service.NewUserService(users, rooms, members, codes, tx, cfg.CodeTTLDays, time.Now).
		WithRoomCapacity(cfg.RoomCapacity).WithModeration(mod, flags).WithNativeLangCooldown(cfg.NativeLangChangeDays)

	// Rate limits live in Redis and fall back to in-process counters while it is down.
	memFull := newFallbackLogger(log, "in-process rate limit counters are full, new keys are not limited", 30*time.Second, time.Now)
	memCounter := ratelimit.NewMemory(time.Now)
	memCounter.WithCap(100_000, func() { memFull(errCountersFull) })
	metrics.RegisterGauge("petbridge_ratelimit_memory_keys", "In-process rate limit counters.",
		func() float64 { return float64(memCounter.Len()) })
	counter := ratelimit.NewFallback(ratelimit.NewRedis(rdb), memCounter,
		newFallbackLogger(log, "redis unavailable, rate limits use in-process counters", 30*time.Second, time.Now))

	// Realtime: room seqs and ws:events in Redis; while Redis is down, events
	// are delivered by this node's hub directly (backend TRD 7.3).
	rtCfg := service.DefaultRealtimeConfig(cfg.MinAppVersion)
	hub := service.NewHub(rtCfg)
	pub := service.NewEventPublisher(realtime.NewBus(rdb, "ws:events", ""), hub,
		newFallbackLogger(log, "redis unavailable, realtime events delivered locally", 30*time.Second, time.Now))
	notifier := service.NewPushDispatcher(users, blocks, queue.New(rdb), pushstore.New(rdb, ""), time.Now, log).
		WithInbox(repository.NewInboxRepo(pool), repository.NewReactionRepo(pool), pub)
	presence := service.NewPresenceService(realtime.NewPresenceStore(rdb, "", rtCfg.PresenceTTL), hub, rooms, pub, rtCfg, time.Now)
	pub.SetPresence(presence)
	// A node that dies never announces its users offline; the others notice
	// their presence entries expire (backend TRD 7.3, v1.8).
	go presence.RunSweeper(ctx, rtCfg.PresenceTTL/2)
	pub.SetLogger(log)
	go pub.Run(ctx)
	// A deadlock or serialization failure rolls the transaction back whole; run it once more.
	retryTx := service.RetryTx{Inner: tx, Retryable: repository.IsRetryableTxError}
	bans := repository.NewBanRepo(pool)
	joinSvc := service.NewJoinService(users, rooms, members, codes, bans,
		repository.NewRewardRepo(pool), retryTx, ratelimit.NewJoinGuard(counter), pub,
		service.JoinConfig{
			CodeTTLDays:       cfg.CodeTTLDays,
			RewardCount:       cfg.RewardCodeCount,
			RewardLifetimeCap: cfg.RewardCodeLifetimeCap,
		}, time.Now).WithNotifier(notifier)

	authn := middleware.Auth(issuer, userSvc)
	var googleVerifier idtoken.Verifier = idtoken.NotConfiguredVerifier{}
	if cfg.GoogleClientID != "" {
		googleVerifier = idtoken.NewGoogleVerifier(cfg.GoogleClientID)
	}
	authHandler := handler.NewAuthHandler(authSvc, cfg.DevLoginEnabled, idtoken.NotConfiguredVerifier{}, googleVerifier).
		WithLoginLimit(middleware.RateLimitIP(counter, "login", 30, time.Minute)).
		// A slow identity provider must not take every request slot.
		WithLoginLimit(middleware.InFlight(40, 2*time.Second, rejected("login"))).
		WithRefreshLimit(middleware.RateLimitIP(counter, "refresh", 60, time.Minute)).
		WithEmailHash(emailhash.New(cfg.JWTSigningKey))
	deletion := service.NewDeletionService(tx, users, repository.NewAccountCleanupRepo(pool), time.Now, log).
		WithNotify(rooms, pub, notifier)
	userHandler := handler.NewUserHandler(userSvc, authn).WithDeletion(deletion, middleware.AuthAllowPending(issuer, userSvc)).
		WithExport(service.NewExportService(tx, repository.NewExportRepo(pool), time.Now),
			middleware.RateLimitUserReason(counter, "export", "export_hourly", 3, time.Hour), 60*time.Second).
		// Each export holds one of the 20 pooled connections for up to 60s.
		WithExportGate(middleware.InFlight(3, 0, rejected("export"))).
		// Every request or restore notifies all roommates; push merging and the daily cap do not apply.
		WithDeletionLimit(middleware.RateLimitUser(counter, "deletion", 5, time.Hour))
	manageSvc := service.NewManageService(users, rooms, members, codes, bans, retryTx, pub,
		service.ManageConfig{
			CodeTTLDays:     cfg.CodeTTLDays,
			RegenDailyLimit: cfg.OwnerRegenDailyLimit,
			LifetimeCap:     cfg.RewardCodeLifetimeCap,
		}, time.Now).WithNotifier(notifier)
	// Login, refresh and restore finish an expired deletion on the spot (B7b spec 5.3, 5.4).
	deletion.WithRooms(manageSvc, members, rooms)
	authSvc.WithDeletion(deletion)
	roomHandler := handler.NewRoomHandler(joinSvc, service.NewRoomService(rooms, users, codes, cfg.OwnerRegenDailyLimit, time.Now), authn).WithManage(manageSvc).
		WithJoinLimit(middleware.InFlight(8, 2*time.Second, rejected("join")))
	codeHandler := handler.NewCodeHandler(service.NewCodeService(codes, time.Now).WithShare(rooms, members, users), authn).
		WithShareLimit(middleware.RateLimitUser(counter, "sharecard", 30, time.Minute))
	// Upgrades are limited per IP (generous: carrier NAT shares IPs) and per
	// user; the socket itself closes when the access token expires.
	wsHandler := handler.NewWsHandler(hub, presence, service.NewRealtimeService(rooms, members, presence, pub, pub).WithCheckins(checkins, time.Now),
		users, issuer, rtCfg, authn).
		WithUpgradeLimit(middleware.RateLimitIP(counter, "ws", 60, time.Minute),
			middleware.RateLimitUser(counter, "ws", 20, time.Minute)).
		WithMaxConns(10_000, rejected("ws")).
		WithLogger(log)

	// Messages: translations go to the queue; when enqueueing fails this
	// process translates inline and publishes through its own hub (backend TRD 7.4).
	providers, err := bootstrap.Providers(ctx, cfg)
	if err != nil {
		log.Error("ai providers unavailable", "error", err.Error())
		os.Exit(1)
	}
	// One meter for the gateway and the polish quota, so both see the same spend.
	meter := aistore.NewCostMeter(rdb, newFallbackLogger(log, "redis unavailable, ai cost meter uses local counters", 30*time.Second, time.Now))
	registerCost(meter)
	gw := service.NewAIGateway(providers, aistore.NewCache(rdb), meter,
		service.GatewayConfig{
			TranslateTimeout:  service.DefaultTranslateTimeout,
			PolishTimeout:     service.DefaultPolishTimeout,
			MaxConcurrent:     16,
			DailyBudgetMicros: cfg.AIDailyBudgetMicros,
			ZeroCost:          bootstrap.ZeroCost(cfg),
			Prices:            bootstrap.Prices(cfg),
			OnCall:            metrics.ObserveAI,
		}, time.Now, log)
	msgs := repository.NewMessageRepo(pool)
	reactions := repository.NewReactionRepo(pool)
	inbox := repository.NewInboxRepo(pool)
	q := queue.New(rdb) // shares rdb's fail-fast timeouts; rdb is closed above
	// Inline translations also record usage and hand finished rows to the polish queue.
	translation := service.NewTranslationService(msgs, members, gw, mod, pub, time.Now, log).
		WithUsage(repository.NewAIUsageRepo(pool)).WithPolishQueue(q).
		WithModFlags(flags).WithBlocks(blocks)
	inline := service.NewInlinePool(4, translation.Process, log)
	// Polish quota: 6 a minute and AI_POLISH_DAILY_QUOTA a local day per user, in the same
	// Redis-with-fallback counter as the other limits; refused once today's spend reaches the budget.
	quota := service.NewQuotaService(ratelimit.NewPolishGuard(counter, 6, cfg.AIPolishDailyQuota), meter,
		service.QuotaConfig{Enabled: cfg.AIPolishEnabled, DailyBudgetMicros: cfg.AIDailyBudgetMicros}, time.Now)
	chatSvc := service.NewChatService(tx, users, members, msgs, mod, q, inline, pub, time.Now, log).
		WithPolish(quota, q).WithModFlags(flags).WithBlocks(blocks).WithNotifier(notifier)
	chatHandler := handler.NewChatHandler(chatSvc, authn,
		middleware.RateLimitUser(counter, "msg", 20, time.Minute),
		middleware.RateLimitUser(counter, "msgday", 1000, 24*time.Hour)).
		WithListLimit(middleware.RateLimitUser(counter, "msglist", 120, time.Minute))

	metrics.RegisterGauge("petbridge_ws_connections", "Open WebSocket connections.",
		func() float64 { return float64(wsHandler.Conns()) })

	router := server.NewRouterWith(log, server.Options{
		TrustedProxies: cfg.TrustedProxies,
		MinAppVersion:  cfg.MinAppVersion,
		OnReject:       func(reason string) { metrics.Rejected.WithLabelValues(reason).Inc() },
	}, health, authHandler, userHandler, roomHandler, codeHandler,
		handler.NewConfigHandler(authn), chatHandler, wsHandler,
		handler.NewBlockHandler(service.NewBlockService(users, blocks), authn),
		handler.NewReactionHandler(service.NewReactionService(members, msgs, reactions, blocks, pub, log).WithNotifier(notifier), authn,
			middleware.RateLimitUser(counter, "react", 60, time.Minute)).
			WithCountsLimit(middleware.RateLimitUser(counter, "reactlist", 120, time.Minute)),
		handler.NewInboxHandler(service.NewInboxService(inbox, time.Now), authn,
			middleware.RateLimitUser(counter, "inbox", 60, time.Minute)),
		handler.NewReportHandler(service.NewReportService(users, members, repository.NewReportRepo(pool), time.Now, log), authn),
		handler.NewCheckinHandler(service.NewCheckinService(retryTx, users, rooms, members, checkins, pub, time.Now).WithNotifier(notifier), authn,
			middleware.RateLimitUser(counter, "checkin", 10, time.Minute)),
		handler.NewWidgetHandler(service.NewWidgetService(users, rooms, msgs, presence, time.Now), authn,
			middleware.RateLimitUser(counter, "widget", 30, time.Minute)),
		handler.NewDeviceHandler(service.NewDeviceService(devices, time.Now), authn,
			middleware.RateLimitUser(counter, "device", 10, time.Minute)))
	// The page app stores link to; outside /api/v1, so it is limited per IP here (B8a spec 5.2).
	router.GET("/account/delete", middleware.RateLimitIP(counter, "page", 60, time.Minute),
		handler.NewAccountPageHandler(cfg.SupportEmail).Serve)

	log.Info("starting api", "app_env", cfg.AppEnv, "port", cfg.AppPort, "release", release, "error_reports", errreport.Enabled())
	if err := server.Run(ctx, net.JoinHostPort(cfg.AppHost, strconv.Itoa(cfg.AppPort)), router, log, func() { wsHandler.Shutdown(5 * time.Second) }); err != nil {
		log.Error("server stopped", "error", err.Error())
		os.Exit(1)
	}
}

// rejected counts requests refused for reason.
func rejected(reason string) func() {
	return func() { metrics.Rejected.WithLabelValues(reason).Inc() }
}

// registerCost exposes today's AI spend as the budget sees it.
func registerCost(meter service.CostMeter) {
	metrics.RegisterGauge("petbridge_ai_cost_micros_today", "AI spend of the UTC day in micro-USD.", func() float64 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		n, _ := meter.Total(ctx, time.Now().UTC().Format("20060102"))
		return float64(n)
	})
}
