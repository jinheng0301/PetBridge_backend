// Command loadgen runs the load scenarios of backend TRD 16 against a running
// API (B8a spec 5.6). Users are created straight in a database whose name
// ends in _load; the API under test must use the same database and the fake
// AI provider, and trust 127.0.0.1 and ::1 as proxies so each simulated user can
// arrive from its own X-Forwarded-For address.
//
//	loadgen ws   -users 1000 -hold 5m
//	loadgen room -rooms 20 -rate 1s -dur 5m
//	loadgen join -qps 50 -dur 1m
//	loadgen ai   -users 20
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/jinheng0301/petbridge/internal/config"
	"github.com/jinheng0301/petbridge/internal/platform/db"
)

const usage = `usage: loadgen <ws|room|join|ai> [flags]
  common: -base http://127.0.0.1:8090 -metrics http://localhost:9090/metrics -prefix lg
  ws:   -users 1000 -hold 5m
  room: -rooms 20 -rate 1s -dur 5m
  join: -qps 50 -dur 1m
  ai:   -users 20 -sends 35`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	base := fs.String("base", "http://127.0.0.1:8090", "API base URL")
	metricsURL := fs.String("metrics", "", "API metrics URL, read before and after")
	prefix := fs.String("prefix", "lg", "email prefix of the created users")
	users := fs.Int("users", 1000, "ws/ai: simulated users")
	hold := fs.Duration("hold", 5*time.Minute, "ws: how long to hold the connections")
	rooms := fs.Int("rooms", 20, "room: full rooms")
	rate := fs.Duration("rate", time.Second, "room: one letter per room this often")
	dur := fs.Duration("dur", time.Minute, "room/join: how long to run")
	qps := fs.Int("qps", 50, "join: joins per second")
	sends := fs.Int("sends", 35, "ai: letters with polish per user")
	_ = fs.Parse(os.Args[2:])

	cfg, err := config.LoadFromProcess()
	if err != nil {
		fail(err)
	}
	if err := checkLoadDB(cfg.DatabaseURL); err != nil {
		fail(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := ready(*base); err != nil {
		fail(err)
	}
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		fail(err)
	}
	defer pool.Close()
	w := newWorld(pool, cfg.JWTSigningKey, fmt.Sprintf("%s-%d", *prefix, time.Now().Unix()))
	c := newClient(*base)

	fmt.Println("metrics before:\n" + metricsSnapshot(*metricsURL))
	start := time.Now()
	switch cmd {
	case "ws":
		err = runWS(ctx, w, c, *users, *hold)
	case "room":
		err = runRoom(ctx, w, c, *rooms, *rate, *dur)
	case "join":
		err = runJoin(ctx, w, c, *qps, *dur)
	case "ai":
		err = runAI(ctx, w, c, *users, *sends)
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	fmt.Printf("elapsed %v\n", time.Since(start).Round(time.Second))
	fmt.Println("metrics after:\n" + metricsSnapshot(*metricsURL))
	if err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "loadgen:", err)
	os.Exit(1)
}

// ready requires /readyz to say ok: a degraded API would measure the fallback paths.
func ready(base string) error {
	r, _ := newClient(base).do(context.Background(), vuser{}, "GET", "/readyz", nil)
	if r.Status != 200 || !strings.Contains(string(r.Data), `"ok"`) {
		return fmt.Errorf("API at %s is not ready (%s %s)", base, r.label(), r.Data)
	}
	return nil
}

// runWS holds n sockets open and reports how many dropped early.
func runWS(ctx context.Context, w *world, c *client, n int, hold time.Duration) error {
	fmt.Printf("creating %d users...\n", n)
	us, err := w.usersN(ctx, n, 16)
	if err != nil {
		return err
	}
	var connectT Recorder
	var outcome Tally
	var live, dropped atomic.Int64
	hctx, cancel := context.WithTimeout(ctx, hold)
	defer cancel()
	var wg sync.WaitGroup
	sem := make(chan struct{}, 50) // ramp: at most 50 handshakes at once
	for _, u := range us {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, took, err := c.dial(hctx, u)
			<-sem
			if err != nil {
				outcome.Inc("dial " + shortErr(err))
				return
			}
			outcome.Inc("connected")
			connectT.Add(took)
			live.Add(1)
			err = readFrames(hctx, conn, func(frame) {})
			live.Add(-1)
			if hctx.Err() == nil {
				dropped.Add(1)
				outcome.Inc("dropped " + shortErr(err))
			}
			conn.Close(websocket.StatusNormalClosure, "")
		}()
	}
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-hctx.Done():
				return
			case <-t.C:
				fmt.Printf("  live=%d dropped=%d\n", live.Load(), dropped.Load())
			}
		}
	}()
	wg.Wait()
	fmt.Printf("ws: %s\nconnect: %s\n", outcome.String(), connectT.String())
	return nil
}

// runRoom fills rooms, subscribes every member and sends one direct letter per
// room every rate; latency is from the send to the peer's message.new.
func runRoom(ctx context.Context, w *world, c *client, m int, rate, dur time.Duration) error {
	fmt.Printf("creating %d full rooms...\n", m)
	rooms, err := w.fullRooms(ctx, m, 5)
	if err != nil {
		return err
	}
	var deliver, sendT Recorder
	var sendOut, wsOut Tally
	var seen sync.Map // receiver+text: a letter counts once per receiver
	rctx, cancel := context.WithTimeout(ctx, dur+10*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	var subscribed sync.WaitGroup
	for ri, group := range rooms {
		for _, u := range group {
			wg.Add(1)
			subscribed.Add(1)
			go func() {
				defer wg.Done()
				conn, _, err := c.dial(rctx, u)
				if err != nil {
					wsOut.Inc("dial " + shortErr(err))
					subscribed.Done()
					return
				}
				defer conn.Close(websocket.StatusNormalClosure, "")
				_ = sendFrame(rctx, conn, "room.sub", fmt.Sprintf("s%d", ri), map[string]string{"room_id": group[0].Room})
				subscribed.Done()
				err = readFrames(rctx, conn, func(f frame) {
					if f.T != "message.new" {
						return
					}
					var d struct {
						Message struct {
							Text   string `json:"text"`
							Sender struct {
								ID string `json:"user_id"`
							} `json:"sender"`
						} `json:"message"`
					}
					m := &d.Message
					if json.Unmarshal(f.D, &d) != nil || m.Sender.ID == u.ID || !strings.HasPrefix(m.Text, "lg ") {
						return
					}
					if _, dup := seen.LoadOrStore(u.ID+m.Text, true); dup {
						wsOut.Inc("duplicate message.new")
						return
					}
					if ns, err := strconv.ParseInt(strings.TrimPrefix(m.Text, "lg "), 10, 64); err == nil {
						deliver.Add(time.Since(time.Unix(0, ns)))
					}
				})
				if rctx.Err() == nil {
					wsOut.Inc("dropped " + shortErr(err))
				}
			}()
		}
	}
	subscribed.Wait()
	time.Sleep(2 * time.Second) // let the subscriptions settle
	fmt.Println("sending...")
	end := time.Now().Add(dur)
	var sent atomic.Int64
	for ri, group := range rooms {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t := time.NewTicker(rate)
			defer t.Stop()
			for i := 0; time.Now().Before(end); i++ {
				select {
				case <-rctx.Done():
					return
				case <-t.C:
				}
				from, to := group[i%5], group[(i+1)%5]
				r, took := c.do(rctx, from, "POST", "/api/v1/rooms/"+group[0].Room+"/messages", map[string]any{
					"client_msg_id": fmt.Sprintf("lg-%d-%d-%d", ri, i, time.Now().UnixNano()),
					"kind":          "text", "scope": "dm", "to_user_id": to.ID,
					"text": fmt.Sprintf("lg %d", time.Now().UnixNano()),
				})
				sendOut.Inc(r.label())
				sendT.Add(took)
				sent.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("sent %d: %s\nsend: %s\ndelivered: %s\nws: %s\n", sent.Load(), sendOut.String(), sendT.String(), deliver.String(), wsOut.String())
	return nil
}

// runJoin redeems codes at qps for dur, each with a new user from its own IP.
func runJoin(ctx context.Context, w *world, c *client, qps int, dur time.Duration) error {
	n := qps * int(dur/time.Second)
	owners := (n + 3) / 4
	fmt.Printf("creating %d owners with 4 codes each and %d joiners...\n", owners, n)
	ownerUsers, err := w.usersN(ctx, owners, 16)
	if err != nil {
		return err
	}
	var codes []string
	for _, o := range ownerUsers {
		cs, err := w.mintCodes(ctx, o.Room, 4)
		if err != nil {
			return err
		}
		codes = append(codes, cs...)
	}
	joiners, err := w.usersN(ctx, n, 16)
	if err != nil {
		return err
	}
	var lat Recorder
	var out Tally
	var wg sync.WaitGroup
	t := time.NewTicker(time.Second / time.Duration(qps))
	defer t.Stop()
	for i := 0; i < n; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, took := c.do(ctx, joiners[i], "POST", "/api/v1/rooms/join", map[string]string{"code": codes[i]})
			out.Inc(r.label())
			lat.Add(took)
		}()
	}
	wg.Wait()
	fmt.Printf("join: %s\nlatency: %s\n", out.String(), lat.String())
	return nil
}

// runAI has each user send letters asking for polish until the daily polish
// quota or the budget stops it; the tally shows where the limits bit.
func runAI(ctx context.Context, w *world, c *client, n, sends int) error {
	groups := (n + 4) / 5
	rooms, err := w.fullRooms(ctx, groups, 5)
	if err != nil {
		return err
	}
	var out Tally
	var wg sync.WaitGroup
	for _, group := range rooms {
		for i, u := range group {
			wg.Add(1)
			go func() {
				defer wg.Done()
				peer := group[(i+1)%5]
				for k := 0; k < sends; k++ {
					r, _ := c.do(ctx, u, "POST", "/api/v1/rooms/"+group[0].Room+"/messages", map[string]any{
						"client_msg_id": fmt.Sprintf("ai-%s-%d", u.ID[:8], k), "kind": "text", "scope": "dm",
						"to_user_id": peer.ID, "text": fmt.Sprintf("hello number %d", k), "polish": true,
					})
					out.Inc(r.label())
					// The send limit is 20 a minute; stay just under it.
					select {
					case <-ctx.Done():
						return
					case <-time.After(3100 * time.Millisecond):
					}
				}
			}()
		}
	}
	wg.Wait()
	var spent int64
	_ = w.pool.QueryRow(ctx, `select coalesce(sum(calls), 0) from ai_usage_daily where kind = 'polish'`).Scan(&spent)
	fmt.Printf("ai sends: %s\npolish uses recorded: %d\n", out.String(), spent)
	return nil
}
