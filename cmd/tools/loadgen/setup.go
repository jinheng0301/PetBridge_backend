package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/platform/ratelimit"
	"github.com/jinheng0301/petbridge/internal/repository"
	"github.com/jinheng0301/petbridge/internal/service"
)

// vuser is one simulated user: an onboarded account and a token.
type vuser struct {
	ID    string
	Token string
	IP    string // sent as X-Forwarded-For, so per-IP limits see many clients
	Room  string // the user's own room
}

// world creates users straight through the services, the way cmd/tools/seed
// does: logging in a thousand users over HTTP would hit the login limits,
// which are not what a load test measures.
type world struct {
	pool   *pgxpool.Pool
	auth   *service.AuthService
	users  *service.UserService
	codes  *repository.InviteCodeRepo
	joins  *service.JoinService
	issuer *service.Issuer
	prefix string
	next   int
	mu     sync.Mutex
}

// checkLoadDB refuses any database whose name does not end in _load.
func checkLoadDB(dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return fmt.Errorf("unparsable DATABASE_URL")
	}
	if name := strings.TrimPrefix(u.Path, "/"); !strings.HasSuffix(name, "_load") {
		return fmt.Errorf("refusing to write load-test users to %q: DATABASE_URL must name a database ending in _load", name)
	}
	return nil
}

func newWorld(pool *pgxpool.Pool, signingKey, prefix string) *world {
	tx := repository.NewTxManager(pool)
	users := repository.NewUserRepo(pool)
	codes := repository.NewInviteCodeRepo(pool)
	return &world{
		pool: pool,
		auth: service.NewAuthService(users, repository.NewAuthIdentityRepo(pool), repository.NewRefreshTokenRepo(pool), tx,
			service.NewIssuer(signingKey, time.Minute, time.Now), time.Hour),
		users: service.NewUserService(users, repository.NewRoomRepo(pool), repository.NewRoomMemberRepo(pool), codes, tx, 7, time.Now),
		codes: codes,
		joins: service.NewJoinService(users, repository.NewRoomRepo(pool), repository.NewRoomMemberRepo(pool), codes,
			repository.NewBanRepo(pool), repository.NewRewardRepo(pool), tx, ratelimit.NewJoinGuard(ratelimit.NewMemory(time.Now)),
			service.NopPublisher{}, service.JoinConfig{CodeTTLDays: 7, RewardCount: 3, RewardLifetimeCap: 20}, time.Now),
		// Two hours: the API closes a socket when its token expires.
		issuer: service.NewIssuer(signingKey, 2*time.Hour, time.Now),
		prefix: prefix,
	}
}

var langs = []string{"ja", "ko", "zh-Hant", "zh-Hans", "en"}

// newUser creates and onboards one user.
func (w *world) newUser(ctx context.Context) (vuser, error) {
	w.mu.Lock()
	w.next++
	n := w.next
	w.mu.Unlock()
	uid, err := w.auth.EnsureUser(ctx, "dev", fmt.Sprintf("%s-%d@load.local", w.prefix, n))
	if err != nil {
		return vuser{}, err
	}
	res, err := w.users.Onboard(ctx, uid, model.OnboardingInput{
		NativeLang: langs[n%len(langs)], MBTI: "ENFP", Nickname: fmt.Sprintf("lg%d", n), AgeBand: "18_plus", TZ: "Asia/Tokyo",
	})
	if err != nil {
		return vuser{}, err
	}
	tok, err := w.issuer.Sign(uid)
	if err != nil {
		return vuser{}, err
	}
	return vuser{ID: uid, Token: tok, IP: fmt.Sprintf("10.%d.%d.%d", (n>>16)&255, (n>>8)&255, n&255), Room: res.Room.ID}, nil
}

// users creates n users with par workers.
func (w *world) usersN(ctx context.Context, n, par int) ([]vuser, error) {
	out := make([]vuser, n)
	errs := make(chan error, n)
	sem := make(chan struct{}, par)
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			u, err := w.newUser(ctx)
			if err != nil {
				errs <- err
				return
			}
			out[i] = u
		}()
	}
	wg.Wait()
	close(errs)
	if err := <-errs; err != nil {
		return nil, err
	}
	return out, nil
}

const codeAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

func randomCode() string {
	b := make([]byte, 8)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		b[i] = codeAlphabet[n.Int64()]
	}
	return string(b)
}

// mintCodes adds n unused zero codes to room.
func (w *world) mintCodes(ctx context.Context, room string, n int) ([]string, error) {
	var out []string
	for len(out) < n {
		c := randomCode()
		err := w.codes.InsertZero(ctx, c, room, time.Now().Add(7*24*time.Hour))
		if errors.Is(err, model.ErrAlreadyExists) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// fullRooms makes m rooms of size members each (owner included), seated
// through real joins. It returns each room's members, owner first.
func (w *world) fullRooms(ctx context.Context, m, size int) ([][]vuser, error) {
	all, err := w.usersN(ctx, m*size, 16)
	if err != nil {
		return nil, err
	}
	rooms := make([][]vuser, m)
	for i := range rooms {
		group := all[i*size : (i+1)*size]
		codes, err := w.mintCodes(ctx, group[0].Room, size-1)
		if err != nil {
			return nil, err
		}
		for j, c := range codes {
			if _, err := w.joins.Join(ctx, group[j+1].ID, group[j+1].IP, c); err != nil {
				return nil, fmt.Errorf("seating %s: %w", group[j+1].ID, err)
			}
		}
		rooms[i] = group
	}
	return rooms, nil
}
