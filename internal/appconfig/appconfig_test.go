package appconfig

import (
	"strings"
	"testing"
)

func set(t *testing.T, kv map[string]string) {
	t.Helper()
	for _, k := range []string{"APP_ORIGIN", "APP_SECRET", "MAIL_DRIVER", "RESEND_API_KEY", "MAIL_FROM", "KOINE_TEST_HOOKS", "KOINE_STAGING", "TRUST_FLY_CLIENT_IP", "APP_EXTRA_ORIGINS", "CONTENT_EXPECTED_HASH", "AUTH_EMAIL_LIMIT", "AUTH_IP_LIMIT"} {
		t.Setenv(k, kv[k])
	}
}

func TestProductionFailsClosed(t *testing.T) {
	good := map[string]string{"APP_ORIGIN": "https://koinedidasko.com", "APP_SECRET": strings.Repeat("k", 40), "RESEND_API_KEY": "re_x", "MAIL_FROM": "Koine <login@koinedidasko.com>"}
	set(t, good)
	c, err := Load(true, true)
	if err != nil || c.MailDriver != "resend" || c.TestHooks {
		t.Fatalf("valid production config rejected: %v %+v", err, c)
	}
	if got := c.AllowedOrigins(":8080"); len(got) != 1 || got[0] != "https://koinedidasko.com" {
		t.Fatalf("production must allow only the configured origin: %v", got)
	}
	for name, mut := range map[string]func(map[string]string){
		"missing origin":        func(m map[string]string) { m["APP_ORIGIN"] = "" },
		"http origin":           func(m map[string]string) { m["APP_ORIGIN"] = "http://koinedidasko.com" },
		"origin with a path":    func(m map[string]string) { m["APP_ORIGIN"] = "https://koinedidasko.com/app" },
		"short secret":          func(m map[string]string) { m["APP_SECRET"] = "short" },
		"placeholder secret":    func(m map[string]string) { m["APP_SECRET"] = "dev-only-secret-not-for-production-0123456789" },
		"dev mail sink":         func(m map[string]string) { m["MAIL_DRIVER"] = "dev" },
		"resend without key":    func(m map[string]string) { m["RESEND_API_KEY"] = "" },
		"resend without sender": func(m map[string]string) { m["MAIL_FROM"] = "" },
		"test hooks":            func(m map[string]string) { m["KOINE_TEST_HOOKS"] = "1" },
		"unknown mail driver":   func(m map[string]string) { m["MAIL_DRIVER"] = "smtp" },
	} {
		m := map[string]string{}
		for k, v := range good {
			m[k] = v
		}
		mut(m)
		set(t, m)
		if _, err := Load(true, true); err == nil {
			t.Errorf("%s: accepted in production", name)
		}
	}
	set(t, good)
	if _, err := Load(true, false); err == nil {
		t.Error("insecure cookies accepted in production")
	}
}

func TestUnreadableSettingsAreRefused(t *testing.T) {
	load := func(name, value string) (Config, error) {
		m := map[string]string{"APP_ORIGIN": "http://127.0.0.1:5173", "APP_SECRET": strings.Repeat("d", 40)}
		if name != "" {
			m[name] = value
		}
		set(t, m)
		return Load(false, false)
	}
	for name, values := range map[string][]string{
		"TRUST_FLY_CLIENT_IP": {"yes"},
		"KOINE_TEST_HOOKS":    {"on"},
		"KOINE_STAGING":       {"2"},
		"AUTH_EMAIL_LIMIT":    {"five", "0"},
		"AUTH_IP_LIMIT":       {"-1", "1.5"},
	} {
		for _, v := range values {
			if _, err := load(name, v); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("%s=%s: the error should name the setting, got %v", name, v, err)
			}
		}
	}

	c, err := load("", "")
	if err != nil || c.TrustFlyClientIP || c.TestHooks || c.Staging || c.EmailLimit != 3 || c.IPLimit != 10 {
		t.Errorf("empty settings should keep their defaults: %v %+v", err, c)
	}
	if c, err = load("TRUST_FLY_CLIENT_IP", "true"); err != nil || !c.TrustFlyClientIP {
		t.Errorf("TRUST_FLY_CLIENT_IP=true: %v %+v", err, c)
	}
	if c, err = load("AUTH_IP_LIMIT", "25"); err != nil || c.IPLimit != 25 {
		t.Errorf("AUTH_IP_LIMIT=25: %v %+v", err, c)
	}
}

func TestDevelopmentDefaults(t *testing.T) {
	set(t, map[string]string{"APP_ORIGIN": "http://127.0.0.1:5173", "APP_SECRET": strings.Repeat("d", 40)})
	c, err := Load(false, false)
	if err != nil || c.MailDriver != "dev" {
		t.Fatalf("development: %v %+v", err, c)
	}
	origins := strings.Join(c.AllowedOrigins(":8080"), " ")
	for _, o := range []string{"http://127.0.0.1:5173", "http://localhost:5173", "http://127.0.0.1:8080"} {
		if !strings.Contains(origins, o) {
			t.Errorf("development should allow %s: %s", o, origins)
		}
	}
}
