package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/joho/godotenv"
)

const (
	msgProxiesRequired = `TRUSTED_PROXIES is required unless APP_ENV=local (use "none" when directly exposed)`
	msgProxiesInvalid  = "TRUSTED_PROXIES must be a list of IPs or CIDRs, or none"
	msgDBTLS           = "DATABASE_URL must be a postgres:// URL with sslmode=verify-full unless APP_ENV=local"
	msgRedisVerify     = "REDIS_URL must not set skip_verify unless APP_ENV=local"
	msgRedisTLS        = "REDIS_URL must use rediss:// or unix:// unless APP_ENV=local or REDIS_ALLOW_PLAINTEXT=true"
)

// staging is a valid non-local configuration.
func staging() map[string]string {
	return with(required(), "APP_ENV", "staging", "JWT_SIGNING_KEY", strings.Repeat("k", 32),
		"DATABASE_URL", "postgres://u:p@h/db?sslmode=verify-full",
		"REDIS_URL", "rediss://h:6379/0", "TRUSTED_PROXIES", "none")
}

func TestLoad_TrustedProxies(t *testing.T) {
	c, err := Load(env(required()))
	if err != nil || len(c.TrustedProxies) != 0 {
		t.Fatalf("local without proxies: %v %v", c, err)
	}
	c, err = Load(env(staging()))
	if err != nil || len(c.TrustedProxies) != 0 {
		t.Fatalf("none: %+v %v", c, err)
	}
	for _, e := range []string{"staging", "production"} {
		_, err = Load(env(with(staging(), "APP_ENV", e, "TRUSTED_PROXIES", "")))
		if p := problems(t, err); !strings.Contains(p, msgProxiesRequired) {
			t.Errorf("%s without proxies: %s", e, p)
		}
	}
	c, err = Load(env(with(required(), "TRUSTED_PROXIES", "10.0.0.1, 172.16.0.0/12")))
	if err != nil || !reflect.DeepEqual(c.TrustedProxies, []string{"10.0.0.1", "172.16.0.0/12"}) {
		t.Fatalf("list: %+v %v", c, err)
	}
	for _, v := range []string{"0.0.0.0/0", "::/0", "abc", "none,10.0.0.1", "10.0.0.1,,10.0.0.2",
		"0.0.0.0/1,128.0.0.0/1", "::ffff:0:0/96", "::ffff:10.0.0.0/104", "2000::/3", "fe80::1%eth0"} {
		_, err = Load(env(with(required(), "TRUSTED_PROXIES", v)))
		if p := problems(t, err); !strings.Contains(p, msgProxiesInvalid) {
			t.Errorf("%q: %s", v, p)
		}
	}
}

func TestLoad_NonLocalDatabaseVerifiesCertificate(t *testing.T) {
	for _, dsn := range []string{
		"postgres://u:p@h/db?sslmode=require", "postgres://u:p@h/db?sslmode=prefer",
		"postgres://u:p@h/db?sslmode=disable", "postgres://u:p@h/db",
		"postgres://u:sslmode=verify-full@h/db",                   // in the password, not the query
		"postgres://u:p@h/db?sslmode=verify-full&sslmode=disable", // ambiguous
		"host=h user=u password=p dbname=db sslmode=require",
		// Keyword form: quoting and spaces can hide what the driver will use.
		"host=h user=u password=p dbname=db sslmode=verify-full",
		"host=h sslmode=verify-full sslmode = disable",
		"host=h password='a sslmode=verify-full b'",
	} {
		_, err := Load(env(with(staging(), "DATABASE_URL", dsn)))
		if p := problems(t, err); !strings.Contains(p, msgDBTLS) {
			t.Errorf("Load %q: %s", dsn, p)
		}
		_, dbErr := LoadDB(env(with(staging(), "DATABASE_URL", dsn)))
		if p := problems(t, dbErr); !strings.Contains(p, msgDBTLS) {
			t.Errorf("LoadDB %q: %s", dsn, p)
		}
	}
	if _, err := LoadDB(env(staging())); err != nil {
		t.Fatal(err)
	}
}

func TestLoad_NonLocalRedisIsEncrypted(t *testing.T) {
	_, err := Load(env(with(staging(), "REDIS_URL", "redis://h:6379/0")))
	if p := problems(t, err); !strings.Contains(p, msgRedisTLS) {
		t.Fatalf("plaintext accepted: %s", p)
	}
	for _, m := range []map[string]string{
		with(staging(), "REDIS_URL", "redis://h:6379/0", "REDIS_ALLOW_PLAINTEXT", "true"),
		with(staging(), "REDIS_URL", "unix:///run/redis.sock"),
		staging(), required(),
	} {
		if _, err := Load(env(m)); err != nil {
			t.Errorf("%s: %v", m["REDIS_URL"], err)
		}
	}
	for _, v := range []string{"rediss://h:6379/0?skip_verify=true", "rediss://h:6379/0?skip_verify=false"} {
		_, err = Load(env(with(staging(), "REDIS_URL", v)))
		if p := problems(t, err); !strings.Contains(p, msgRedisVerify) {
			t.Errorf("%s: %s", v, p)
		}
	}
	_, err = Load(env(with(required(), "REDIS_ALLOW_PLAINTEXT", "perhaps")))
	if p := problems(t, err); !strings.Contains(p, "REDIS_ALLOW_PLAINTEXT must be true or false") {
		t.Fatal(p)
	}
}

func TestLoad_MetricsAddrs(t *testing.T) {
	c, err := Load(env(with(required(), "API_METRICS_ADDR", "127.0.0.1:9091", "WORKER_METRICS_ADDR", "127.0.0.1:9092")))
	if err != nil || c.APIMetricsAddr != "127.0.0.1:9091" || c.WorkerMetricsAddr != "127.0.0.1:9092" {
		t.Fatalf("%+v %v", c, err)
	}
}

// A copied example must start once its JWT key is filled in (README). The
// example ships no key, so nobody runs on a value that is public.
func TestEnvExampleLoads(t *testing.T) {
	m, err := godotenv.Read("../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range m {
		if strings.HasPrefix(v, "#") {
			t.Errorf("%s: its comment became its value %q", k, v)
		}
	}
	if m["JWT_SIGNING_KEY"] != "" {
		t.Fatal("the example must not ship a JWT_SIGNING_KEY")
	}
	if p := problems(t, errOf(Load(env(m)))); !strings.Contains(p, "JWT_SIGNING_KEY") || strings.Contains(p, "\n") {
		t.Fatalf("want only the missing key reported, got: %s", p)
	}
	if _, err := Load(env(with(m, "JWT_SIGNING_KEY", strings.Repeat("k", 32)))); err != nil {
		t.Fatal(err)
	}
}
