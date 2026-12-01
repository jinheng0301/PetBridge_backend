package config

import (
	"strings"
	"testing"
)

func TestLoad_B8aDefaults(t *testing.T) {
	c, err := Load(env(required()))
	if err != nil {
		t.Fatal(err)
	}
	if c.SupportEmail != "" || c.SentryDSN != "" || c.SentryEnvironment != "local" {
		t.Fatalf("support=%q dsn=%q env=%q", c.SupportEmail, c.SentryDSN, c.SentryEnvironment)
	}
}

func TestLoad_B8aValues(t *testing.T) {
	c, err := Load(env(with(required(), "SUPPORT_EMAIL", " help@petbridge.example ",
		"SENTRY_DSN", "https://key@o1.ingest.sentry.io/2", "SENTRY_ENVIRONMENT", "staging")))
	if err != nil {
		t.Fatal(err)
	}
	if c.SupportEmail != "help@petbridge.example" || c.SentryDSN == "" || c.SentryEnvironment != "staging" {
		t.Fatalf("%+v", c)
	}
}

func TestLoad_B8aRejectsBadValues(t *testing.T) {
	_, err := Load(env(with(required(), "SUPPORT_EMAIL", "not-an-address", "SENTRY_DSN", "nope")))
	p := problems(t, err)
	for _, n := range []string{"SUPPORT_EMAIL", "SENTRY_DSN"} {
		if !strings.Contains(p, n) {
			t.Errorf("problems missing %s: %s", n, p)
		}
	}
}
