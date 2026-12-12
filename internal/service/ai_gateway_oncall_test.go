package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jinheng0301/petbridge/pkg/llm"
)

func TestGateway_OnCall(t *testing.T) {
	var got []string
	onCall := func(provider, op, result string, d time.Duration) {
		if d < 0 {
			t.Errorf("duration %v", d)
		}
		got = append(got, provider+" "+op+" "+result)
	}
	req := llm.TranslateRequest{Text: "hello", SrcLang: "en", TgtLang: "ja"}
	run := func(want string, ps []llm.Provider, call func(g *AIGateway)) {
		t.Helper()
		got = nil
		g := NewAIGateway(ps, newOnCallCache(), &onCallMeter{}, GatewayConfig{TranslateTimeout: 50 * time.Millisecond,
			PolishTimeout: 50 * time.Millisecond, MaxConcurrent: 1, DailyBudgetMicros: 1000, OnCall: onCall}, time.Now, discardLog())
		call(g)
		if s := strings.Join(got, "; "); s != want {
			t.Errorf("calls %q, want %q", s, want)
		}
	}
	translate := func(g *AIGateway) { _, _ = g.Translate(context.Background(), req) }

	run("a translate ok; none translate cached", []llm.Provider{&gwProvider{name: "a"}},
		func(g *AIGateway) { translate(g); translate(g) })
	run("a translate timeout; b translate ok",
		[]llm.Provider{&gwProvider{name: "a", sleep: time.Second}, &gwProvider{name: "b"}}, translate)
	run("a translate rate_limited", []llm.Provider{&gwProvider{name: "a", err: llm.ErrRateLimited}}, translate)
	run("a translate overloaded", []llm.Provider{&gwProvider{name: "a", err: llm.ErrOverloaded}}, translate)
	run("a translate timeout", []llm.Provider{&gwProvider{name: "a", err: llm.HTTPError("a", 504, errors.New("deadline"))}}, translate)
	run("a translate bad_output", []llm.Provider{&gwProvider{name: "a", err: llm.ErrBadOutput}}, translate)
	run("a translate error", []llm.Provider{&gwProvider{name: "a", err: errors.New("boom")}}, translate)
	run("a polish ok", []llm.Provider{&gwProvider{name: "a"}}, func(g *AIGateway) {
		_, _ = g.Polish(context.Background(), llm.PolishRequest{Text: "hello there", SrcLang: "en", TgtLang: "ja", MBTI: "INFP", Tier: "t"})
	})
	run("none translate budget", []llm.Provider{&gwProvider{name: "a"}}, func(g *AIGateway) {
		g.meter.(*onCallMeter).total = 2000
		translate(g)
	})
	// Open breaker: 20 failures, then skipped.
	run(strings.TrimSuffix(strings.Repeat("a translate error; ", 20), "; ")+"; a translate breaker_open",
		[]llm.Provider{&gwProvider{name: "a", err: errors.New("boom")}}, func(g *AIGateway) {
			for i := 0; i < 21; i++ {
				translate(g)
			}
		})
}

type onCallCache map[string]string

func newOnCallCache() onCallCache { return onCallCache{} }
func (c onCallCache) Get(_ context.Context, k string) (string, bool, error) {
	v, ok := c[k]
	return v, ok, nil
}
func (c onCallCache) Set(_ context.Context, k, v string, _ time.Duration) error {
	c[k] = v
	return nil
}

type onCallMeter struct{ total int64 }

func (m *onCallMeter) Add(context.Context, string, int64) error     { return nil }
func (m *onCallMeter) Total(context.Context, string) (int64, error) { return m.total, nil }
