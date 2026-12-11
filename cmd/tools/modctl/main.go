// Command modctl is the operator CLI for moderation: review flags and
// reports, ban and unban users, and (B8a) find an account by its login email
// and start its deletion for an emailed request.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/config"
	"github.com/jinheng0301/petbridge/internal/platform/db"
	"github.com/jinheng0301/petbridge/internal/platform/emailhash"
	"github.com/jinheng0301/petbridge/internal/platform/logid"
	"github.com/jinheng0301/petbridge/internal/platform/pushstore"
	"github.com/jinheng0301/petbridge/internal/platform/queue"
	"github.com/jinheng0301/petbridge/internal/platform/realtime"
	pbredis "github.com/jinheng0301/petbridge/internal/platform/redis"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

func main() {
	cfg, err := config.LoadFromProcess()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "modctl:", err)
		os.Exit(1)
	}
	defer pool.Close()
	deps := Deps{Hash: emailhash.New(cfg.JWTSigningKey)}
	if len(os.Args) > 1 && os.Args[1] == "delete" {
		del, closeFn := newDeleter(ctx, cfg, pool)
		defer closeFn()
		deps.Deleter = del
	}
	if err := RunWith(ctx, pool, os.Args[1:], os.Stdout, time.Now, logid.New(cfg.JWTSigningKey), deps); err != nil {
		fmt.Fprintln(os.Stderr, "modctl:", err)
		os.Exit(1)
	}
}

// newDeleter builds the deletion service the way the worker builds its event
// publisher: WS events go out on the Redis channel ws:events, which every api
// instance relays to its connections; pushes go to the asynq queue. Without
// Redis the deletion still happens, but roommates are not told (B8a spec 5.2).
func newDeleter(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool) (*service.DeletionService, func()) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	rdb, err := pbredis.New(cfg.RedisURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, "modctl: invalid redis configuration:", err)
		os.Exit(1)
	}
	if err := pbredis.Ping(ctx, rdb); err != nil {
		fmt.Fprintln(os.Stderr, "warning: redis unavailable, roommates will not be notified:", err)
	}
	users := repository.NewUserRepo(pool)
	rtCfg := service.DefaultRealtimeConfig(cfg.MinAppVersion)
	pub := service.NewEventPublisher(realtime.NewBus(rdb, "ws:events", ""), service.NewHub(rtCfg),
		func(err error) { fmt.Fprintln(os.Stderr, "warning: a realtime event was not sent:", err) })
	notifier := service.NewPushDispatcher(users, repository.NewBlockRepo(pool), queue.New(rdb), pushstore.New(rdb, ""), time.Now, log).
		WithInbox(repository.NewInboxRepo(pool), repository.NewReactionRepo(pool), pub)
	pub.SetLogger(log)
	del := service.NewDeletionService(repository.NewTxManager(pool), users, repository.NewAccountCleanupRepo(pool), time.Now, log).
		WithNotify(repository.NewRoomRepo(pool), pub, notifier)
	return del, func() { _ = rdb.Close() }
}
