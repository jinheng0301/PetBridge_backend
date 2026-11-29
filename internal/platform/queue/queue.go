// Package queue is the asynq client that hands translation, polish and push work to the worker.
package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	goredis "github.com/redis/go-redis/v9"

	"github.com/jinheng0301/petbridge/internal/model"
)

const (
	TypeTranslate  = "translate"
	QueueTranslate = "translate"
	TypePolish     = "polish"
	QueuePolish    = "polish"
	TypePushSend   = "push:send"
	TypePushWidget = "push:widget"
	QueuePush      = "push"
	maxRetry       = 2

	pushTimeout   = 10 * time.Second
	pushRetention = 10 * time.Minute
)

// TranslatePayload is the task body. It carries only the id, never text.
type TranslatePayload struct {
	MessageID string `json:"message_id"`
}

// PolishPayload is the polish task body. It carries only the delivery id.
type PolishPayload struct {
	DeliveryID string `json:"delivery_id"`
}

// Queue enqueues tasks into Redis. It implements service.TranslateQueue and service.PolishQueue.
type Queue struct {
	c *asynq.Client
}

// New builds the queue on the process's shared Redis client, so enqueueing
// inherits its fail-fast timeouts and no-retry policy (TRD 12.2) instead of
// asynq's own slower defaults. The caller owns rdb and closes it.
func New(rdb *goredis.Client) *Queue {
	return &Queue{c: asynq.NewClientFromRedisClient(rdb)}
}

// EnqueueTranslate adds translate:{messageID}[:dedupe]. A task with the same id
// still in the queue counts as success.
func (q *Queue) EnqueueTranslate(ctx context.Context, messageID, dedupe string) error {
	payload, err := json.Marshal(TranslatePayload{MessageID: messageID})
	if err != nil {
		return err
	}
	id := "translate:" + messageID
	if dedupe != "" {
		id += ":" + dedupe
	}
	_, err = q.c.EnqueueContext(ctx, asynq.NewTask(TypeTranslate, payload),
		asynq.TaskID(id), asynq.Queue(QueueTranslate), asynq.MaxRetry(maxRetry))
	if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		return fmt.Errorf("queue: enqueue translate: %w", err)
	}
	return nil
}

// EnqueuePolish adds polish:{deliveryID}[:dedupe]. A task with the same id
// still in the queue counts as success.
func (q *Queue) EnqueuePolish(ctx context.Context, deliveryID, dedupe string) error {
	payload, err := json.Marshal(PolishPayload{DeliveryID: deliveryID})
	if err != nil {
		return err
	}
	id := "polish:" + deliveryID
	if dedupe != "" {
		id += ":" + dedupe
	}
	_, err = q.c.EnqueueContext(ctx, asynq.NewTask(TypePolish, payload),
		asynq.TaskID(id), asynq.Queue(QueuePolish), asynq.MaxRetry(maxRetry))
	if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		return fmt.Errorf("queue: enqueue polish: %w", err)
	}
	return nil
}

// EnqueuePush adds one notification job under taskID. A task with the same
// id still kept by asynq counts as success.
func (q *Queue) EnqueuePush(ctx context.Context, j model.PushJob, taskID string) error {
	payload, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return q.enqueuePush(ctx, asynq.NewTask(TypePushSend, payload), taskID)
}

// EnqueueWidget adds one widget-refresh job under taskID; a zero at runs it
// now, otherwise at that time.
func (q *Queue) EnqueueWidget(ctx context.Context, j model.WidgetJob, taskID string, at time.Time) error {
	payload, err := json.Marshal(j)
	if err != nil {
		return err
	}
	var opts []asynq.Option
	if !at.IsZero() {
		opts = append(opts, asynq.ProcessAt(at))
	}
	return q.enqueuePush(ctx, asynq.NewTask(TypePushWidget, payload), taskID, opts...)
}

func (q *Queue) enqueuePush(ctx context.Context, t *asynq.Task, taskID string, extra ...asynq.Option) error {
	opts := append([]asynq.Option{asynq.TaskID(taskID), asynq.Queue(QueuePush), asynq.MaxRetry(maxRetry),
		asynq.Timeout(pushTimeout), asynq.Retention(pushRetention)}, extra...)
	_, err := q.c.EnqueueContext(ctx, t, opts...)
	if err != nil && !errors.Is(err, asynq.ErrTaskIDConflict) {
		return fmt.Errorf("queue: enqueue %s: %w", t.Type(), err)
	}
	return nil
}

// ServerRedisOpt builds the asynq server's connection options from the
// process's go-redis client, so the worker reads exactly the address,
// credentials, DB and TLS the api's go-redis parsed from REDIS_URL. The server
// opens its own connections (blocking dequeues outlast rdb's 2s timeouts).
func ServerRedisOpt(rdb *goredis.Client) asynq.RedisClientOpt {
	o := rdb.Options()
	return asynq.RedisClientOpt{Network: o.Network, Addr: o.Addr, Username: o.Username, Password: o.Password,
		DB: o.DB, TLSConfig: o.TLSConfig}
}

// RetryDelay is the asynq RetryDelayFunc. n is the number of earlier retries
// (asynq passes msg.Retried: 0 for the first retry): 15s first, 60s after.
// Push tasks retry sooner (10s, then 30s): a late notification is worth little.
func RetryDelay(n int, _ error, t *asynq.Task) time.Duration {
	if t != nil && strings.HasPrefix(t.Type(), "push:") {
		if n <= 0 {
			return 10 * time.Second
		}
		return 30 * time.Second
	}
	if n <= 0 {
		return 15 * time.Second
	}
	return 60 * time.Second
}

// Close is a no-op: the Redis connection is shared and closed by its owner
// (asynq refuses to close a shared client).
func (q *Queue) Close() error { return nil }

// Sizes returns a function reporting how many tasks each queue holds (pending,
// active, scheduled and retrying). A queue nothing was ever put in counts 0.
func Sizes(rdb *goredis.Client) func() (map[string]int, error) {
	return sizes(rdb, QueueTranslate, QueuePolish, QueuePush)
}

func sizes(rdb *goredis.Client, names ...string) func() (map[string]int, error) {
	ins := asynq.NewInspectorFromRedisClient(rdb)
	return func() (map[string]int, error) {
		// GetQueueInfo fails with an untyped error on a queue that does not exist.
		existing, err := ins.Queues()
		if err != nil {
			return nil, err
		}
		out := map[string]int{}
		for _, name := range names {
			out[name] = 0
			if !slices.Contains(existing, name) {
				continue
			}
			info, err := ins.GetQueueInfo(name)
			if err != nil {
				return nil, err
			}
			out[name] = info.Pending + info.Active + info.Scheduled + info.Retry
		}
		return out, nil
	}
}
