package config

import (
	"strings"
	"testing"
)

func TestConfig_FCM(t *testing.T) {
	c, err := Load(env(required()))
	if err != nil {
		t.Fatal(err)
	}
	if c.FCMCredentialsFile != "" || c.FCMEndpoint != "https://fcm.googleapis.com" {
		t.Fatalf("defaults: %q %q", c.FCMCredentialsFile, c.FCMEndpoint)
	}
	c, err = Load(env(with(required(), "FCM_CREDENTIALS_FILE", "/secrets/sa.json", "FCM_ENDPOINT", "http://127.0.0.1:9999")))
	if err != nil || c.FCMCredentialsFile != "/secrets/sa.json" || c.FCMEndpoint != "http://127.0.0.1:9999" {
		t.Fatalf("set: %+v %v", c, err)
	}
	// Production starts without FCM credentials (pushes are only logged).
	prod := with(staging(), "APP_ENV", "production", "AI_PROVIDER", "live",
		"AI_PRIMARY", "claude", "ANTHROPIC_API_KEY", "sk-ant-x",
		"DEV_LOGIN_ENABLED", "false", "JWT_SIGNING_KEY", strings.Repeat("k", 32))
	if _, err := Load(env(prod)); err != nil {
		t.Fatalf("production without FCM rejected: %v", err)
	}
}
