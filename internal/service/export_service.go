package service

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// exportPageSize is how many messages are read per query while streaming.
const exportPageSize = 1000

// exportNotes explains the file in every app language (B8a spec 5.1).
var exportNotes = map[string]string{
	"ja":      "PetBridge があなたについて保存しているデータです。手紙は送信から30日で削除されるため、直近30日分のみ含まれます。時刻はすべて UTC です。",
	"ko":      "PetBridge가 회원님에 대해 보관 중인 데이터입니다. 편지는 30일 후 삭제되므로 최근 30일분만 포함됩니다. 모든 시각은 UTC입니다.",
	"zh-Hant": "這是 PetBridge 保存的你的資料。信件在寄出 30 天後刪除，因此只包含最近 30 天的信。所有時間皆為 UTC。",
	"zh-Hans": "这是 PetBridge 保存的你的数据。信件在寄出 30 天后删除，因此只包含最近 30 天的信。所有时间均为 UTC。",
	"en":      "This is the data PetBridge keeps about you. Letters are deleted 30 days after they are sent, so only the last 30 days are included. All times are UTC.",
}

// ReadOnlySnapshotRunner runs fn in one read-only snapshot transaction.
type ReadOnlySnapshotRunner interface {
	WithReadOnlySnapshot(ctx context.Context, fn func(ctx context.Context) error) error
}

// ExportStore is what ExportService reads (repository.ExportRepo).
type ExportStore interface {
	Account(ctx context.Context, userID string) (model.ExportAccount, error)
	Rooms(ctx context.Context, userID string) ([]model.ExportRoom, error)
	PastMemberships(ctx context.Context, userID string) ([]model.ExportPastMembership, error)
	InviteCodes(ctx context.Context, userID string) ([]model.ExportCode, error)
	Checkins(ctx context.Context, userID string) ([]model.ExportCheckin, error)
	Blocks(ctx context.Context, userID string) ([]model.ExportBlock, error)
	Reports(ctx context.Context, userID string) ([]model.ExportReport, error)
	Devices(ctx context.Context, userID string) ([]model.ExportDevice, error)
	SentPage(ctx context.Context, userID, afterID string, limit int) ([]model.ExportSent, error)
	ReceivedPage(ctx context.Context, userID, afterID string, limit int) ([]model.ExportReceived, error)
}

// ExportService writes a user's data export (GET /me/export, B8a spec 5.1).
type ExportService struct {
	tx    ReadOnlySnapshotRunner
	store ExportStore
	now   func() time.Time
}

func NewExportService(tx ReadOnlySnapshotRunner, store ExportStore, now func() time.Time) *ExportService {
	return &ExportService{tx: tx, store: store, now: now}
}

// exportField is one top-level key and its value.
type exportField struct {
	key string
	val any
}

// Write writes userID's export to w as one JSON object. The small parts are
// read before anything is written; the messages are streamed page by page.
// started reports whether any byte reached w: an error after that leaves w
// with an unfinished object, which the caller must not pass off as complete.
func (s *ExportService) Write(ctx context.Context, userID string, w io.Writer) (started bool, err error) {
	cw := &countingWriter{w: w}
	err = s.tx.WithReadOnlySnapshot(ctx, func(ctx context.Context) error {
		head, err := s.head(ctx, userID)
		if err != nil {
			return err
		}
		bw := bufio.NewWriterSize(cw, 64<<10)
		if _, err := bw.WriteString("{"); err != nil {
			return err
		}
		for i, f := range head {
			if i > 0 {
				bw.WriteString(",") //nolint:errcheck // a write error shows up at the next Encode or Flush
			}
			if err := writeKey(bw, f.key, f.val); err != nil {
				return err
			}
		}
		if err := streamPages(ctx, bw, "messages_sent", func(after string) ([]model.ExportSent, string, error) {
			p, err := s.store.SentPage(ctx, userID, after, exportPageSize)
			return p, lastID(p, func(m model.ExportSent) string { return m.ID }), err
		}); err != nil {
			return err
		}
		if err := streamPages(ctx, bw, "messages_received", func(after string) ([]model.ExportReceived, string, error) {
			p, err := s.store.ReceivedPage(ctx, userID, after, exportPageSize)
			return p, lastID(p, func(m model.ExportReceived) string { return m.ID }), err
		}); err != nil {
			return err
		}
		if _, err := bw.WriteString("}\n"); err != nil {
			return err
		}
		return bw.Flush()
	})
	return cw.n > 0, err
}

// head reads everything but the messages.
func (s *ExportService) head(ctx context.Context, userID string) ([]exportField, error) {
	acct, err := s.store.Account(ctx, userID)
	if err != nil {
		return nil, err
	}
	if acct.LoginProviders == nil {
		acct.LoginProviders = []string{}
	}
	fields := []exportField{
		{"schema_version", model.ExportSchemaVersion},
		{"generated_at", s.now().UTC()},
		{"notes", exportNotes},
		{"account", acct},
	}
	add := func(key string, val any, err error) error {
		if err != nil {
			return err
		}
		fields = append(fields, exportField{key, val})
		return nil
	}
	rooms, err := s.store.Rooms(ctx, userID)
	for i := range rooms {
		rooms[i].Decor, rooms[i].Members = orEmpty(rooms[i].Decor), orEmpty(rooms[i].Members)
	}
	if err := add("rooms", orEmpty(rooms), err); err != nil {
		return nil, err
	}
	past, err := s.store.PastMemberships(ctx, userID)
	if err := add("past_memberships", orEmpty(past), err); err != nil {
		return nil, err
	}
	codes, err := s.store.InviteCodes(ctx, userID)
	if err := add("invite_codes", orEmpty(codes), err); err != nil {
		return nil, err
	}
	cks, err := s.store.Checkins(ctx, userID)
	if err := add("checkins", orEmpty(cks), err); err != nil {
		return nil, err
	}
	blocks, err := s.store.Blocks(ctx, userID)
	if err := add("blocks", orEmpty(blocks), err); err != nil {
		return nil, err
	}
	reps, err := s.store.Reports(ctx, userID)
	if err := add("reports", orEmpty(reps), err); err != nil {
		return nil, err
	}
	devs, err := s.store.Devices(ctx, userID)
	if err := add("devices", orEmpty(devs), err); err != nil {
		return nil, err
	}
	return fields, nil
}

// streamPages writes "key":[...] reading pages until one comes back short.
func streamPages[T any](ctx context.Context, bw *bufio.Writer, key string,
	next func(after string) ([]T, string, error)) error {
	if err := writeKey(bw, key, nil); err != nil {
		return err
	}
	bw.WriteString("[") //nolint:errcheck
	after, first := "", true
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		page, last, err := next(after)
		if err != nil {
			return err
		}
		for i := range page {
			if !first {
				bw.WriteString(",") //nolint:errcheck
			}
			first = false
			if err := writeJSON(bw, page[i]); err != nil {
				return err
			}
		}
		if len(page) < exportPageSize {
			break
		}
		after = last
	}
	_, err := bw.WriteString("]")
	return err
}

// writeKey writes ,"key": with ,"key":val when val is not nil. The leading
// comma is the caller's for the first head field; every streamed key adds it.
func writeKey(bw *bufio.Writer, key string, val any) error {
	if val == nil {
		bw.WriteString(",") //nolint:errcheck
	}
	if err := writeJSON(bw, key); err != nil {
		return err
	}
	bw.WriteString(":") //nolint:errcheck
	if val == nil {
		return nil
	}
	return writeJSON(bw, val)
}

// writeJSON writes v as compact JSON.
func writeJSON(bw *bufio.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = bw.Write(b)
	return err
}

func lastID[T any](p []T, id func(T) string) string {
	if len(p) == 0 {
		return ""
	}
	return id(p[len(p)-1])
}

func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// countingWriter counts the bytes that reached w.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
