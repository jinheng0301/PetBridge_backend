package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

type snapRunner struct{ calls int }

func (s *snapRunner) WithReadOnlySnapshot(ctx context.Context, fn func(ctx context.Context) error) error {
	s.calls++
	return fn(ctx)
}

// fakeExportStore serves n sent and n received messages in pages.
type fakeExportStore struct {
	n          int
	accountErr error
	failPage   int // ReceivedPage call (1-based) that fails; 0 = none
	recvCalls  int
}

func (f *fakeExportStore) Account(context.Context, string) (model.ExportAccount, error) {
	return model.ExportAccount{UserID: "u1", Status: "active", LoginProviders: []string{"dev"}}, f.accountErr
}
func (f *fakeExportStore) Rooms(context.Context, string) ([]model.ExportRoom, error) {
	return []model.ExportRoom{}, nil
}
func (f *fakeExportStore) PastMemberships(context.Context, string) ([]model.ExportPastMembership, error) {
	return nil, nil
}
func (f *fakeExportStore) InviteCodes(context.Context, string) ([]model.ExportCode, error) {
	return nil, nil
}
func (f *fakeExportStore) Checkins(context.Context, string) ([]model.ExportCheckin, error) {
	return nil, nil
}
func (f *fakeExportStore) Blocks(context.Context, string) ([]model.ExportBlock, error) {
	return nil, nil
}
func (f *fakeExportStore) Reports(context.Context, string) ([]model.ExportReport, error) {
	return nil, nil
}
func (f *fakeExportStore) Devices(context.Context, string) ([]model.ExportDevice, error) {
	return nil, nil
}

// page returns ids after afterID ("" = 0) up to limit, out of n.
func (f *fakeExportStore) page(afterID string, limit int) []string {
	start := 0
	if afterID != "" {
		fmt.Sscanf(afterID, "m%06d", &start)
	}
	var ids []string
	for i := start + 1; i <= f.n && len(ids) < limit; i++ {
		ids = append(ids, fmt.Sprintf("m%06d", i))
	}
	return ids
}

func (f *fakeExportStore) SentPage(_ context.Context, _ string, afterID string, limit int) ([]model.ExportSent, error) {
	var out []model.ExportSent
	for _, id := range f.page(afterID, limit) {
		out = append(out, model.ExportSent{ID: id, Body: "s"})
	}
	return out, nil
}

func (f *fakeExportStore) ReceivedPage(_ context.Context, _ string, afterID string, limit int) ([]model.ExportReceived, error) {
	f.recvCalls++
	if f.failPage == f.recvCalls {
		return nil, errors.New("statement timeout")
	}
	var out []model.ExportReceived
	for _, id := range f.page(afterID, limit) {
		out = append(out, model.ExportReceived{ID: id, Body: "r"})
	}
	return out, nil
}

func newExportSvc(st *fakeExportStore) (*ExportService, *snapRunner) {
	tx := &snapRunner{}
	return NewExportService(tx, st, func() time.Time { return time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC) }), tx
}

func TestExportService_WritesValidJSON(t *testing.T) {
	svc, tx := newExportSvc(&fakeExportStore{n: 2500})
	var buf bytes.Buffer
	started, err := svc.Write(context.Background(), "u1", &buf)
	if err != nil || !started {
		t.Fatalf("started=%v err=%v", started, err)
	}
	var e model.Export
	if err := json.Unmarshal(buf.Bytes(), &e); err != nil {
		t.Fatalf("not valid JSON: %v", err)
	}
	if e.SchemaVersion != 1 || e.Account.UserID != "u1" || len(e.MessagesSent) != 2500 || len(e.MessagesReceived) != 2500 {
		t.Fatalf("export = v%d %q sent %d recv %d", e.SchemaVersion, e.Account.UserID, len(e.MessagesSent), len(e.MessagesReceived))
	}
	if e.MessagesReceived[2499].ID != "m002500" || len(e.Notes) != 5 || e.Notes["zh-Hans"] == "" {
		t.Fatalf("last id %q notes %v", e.MessagesReceived[2499].ID, e.Notes)
	}
	// Empty lists are [] rather than null.
	if !bytes.Contains(buf.Bytes(), []byte(`"blocks":[]`)) {
		t.Fatalf("empty list not written as []: %s", buf.String()[:300])
	}
	if tx.calls != 1 {
		t.Fatalf("snapshot transactions = %d, want 1", tx.calls)
	}
}

func TestExportService_FailsMidStream(t *testing.T) {
	svc, _ := newExportSvc(&fakeExportStore{n: 2500, failPage: 2})
	var buf bytes.Buffer
	started, err := svc.Write(context.Background(), "u1", &buf)
	if err == nil || !started {
		t.Fatalf("started=%v err=%v", started, err)
	}
	if json.Valid(buf.Bytes()) {
		t.Fatal("a failed export must not look complete")
	}
}

func TestExportService_FailsEarly(t *testing.T) {
	svc, _ := newExportSvc(&fakeExportStore{accountErr: model.ErrNotFound})
	var buf bytes.Buffer
	started, err := svc.Write(context.Background(), "u1", &buf)
	if !errors.Is(err, model.ErrNotFound) || started || buf.Len() != 0 {
		t.Fatalf("started=%v err=%v wrote %d", started, err, buf.Len())
	}
}

// A roommate appears only as the app's name tag shows them: no join time.
func TestExportMember_OnlyNameTagFields(t *testing.T) {
	b, err := json.Marshal(model.ExportMember{Role: "member"})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	for k := range m {
		if k != "nickname" && k != "pet_type" && k != "role" {
			t.Errorf("roommate field %q is not on the name tag", k)
		}
	}
}
