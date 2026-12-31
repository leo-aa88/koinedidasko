// Package appconfig reads the application-level environment (everything the
// Gombit framework config does not own) and fails closed in production.
package appconfig

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config is the application configuration.
type Config struct {
	Production bool
	// Origin is the public origin used in sign-in links and Origin checks.
	Origin string
	// Secret keys the CSRF signature and rate-limit bucket hashes.
	Secret        string
	MailDriver    string // "resend" or "dev"
	ResendAPIKey  string
	MailFrom      string
	SecureCookies bool
	// TrustFlyClientIP reads the client address from the Fly-Client-IP
	// header, which Fly's proxy sets itself. Enable it only on Fly.
	TrustFlyClientIP bool
	// TestHooks enables fake-clock and answer-key endpoints for automated
	// tests. Refused in production.
	TestHooks bool
	// Staging allows a production-mode server to run unreviewed candidate
	// content for a staging smoke test. Never set it on the public app.
	Staging bool
	// ExpectedContentHash, when set, must equal the embedded bundle's hash.
	ExpectedContentHash string
	EmailLimit, IPLimit int
	ExtraOrigins        []string
}

// envBool reads an on/off setting; empty or missing means false. A value it
// cannot read is added to errs.
func envBool(name string, errs *[]string) bool {
	s := os.Getenv(name)
	if s == "" {
		return false
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		*errs = append(*errs, name+" must be true or false")
	}
	return v
}

// envInt reads a positive whole number; empty or missing means def. A value it
// cannot use is added to errs.
func envInt(name string, def int, errs *[]string) int {
	s := os.Getenv(name)
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil || v <= 0 {
		*errs = append(*errs, name+" must be a whole number above 0")
		return def
	}
	return v
}

// Load reads and validates the environment. production comes from the
// framework's environment setting.
func Load(production, cookieSecure bool) (Config, error) {
	var errs []string
	c := Config{
		Production: production, Origin: strings.TrimRight(os.Getenv("APP_ORIGIN"), "/"), Secret: os.Getenv("APP_SECRET"),
		MailDriver: os.Getenv("MAIL_DRIVER"), ResendAPIKey: os.Getenv("RESEND_API_KEY"), MailFrom: os.Getenv("MAIL_FROM"),
		SecureCookies: cookieSecure, TrustFlyClientIP: envBool("TRUST_FLY_CLIENT_IP", &errs), TestHooks: envBool("KOINE_TEST_HOOKS", &errs),
		Staging: envBool("KOINE_STAGING", &errs), ExpectedContentHash: os.Getenv("CONTENT_EXPECTED_HASH"),
		EmailLimit: envInt("AUTH_EMAIL_LIMIT", 3, &errs), IPLimit: envInt("AUTH_IP_LIMIT", 10, &errs),
	}
	if c.MailDriver == "" {
		c.MailDriver = "resend"
		if !production && c.ResendAPIKey == "" {
			c.MailDriver = "dev"
		}
	}
	for _, o := range strings.Split(os.Getenv("APP_EXTRA_ORIGINS"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			c.ExtraOrigins = append(c.ExtraOrigins, o)
		}
	}
	u, err := url.Parse(c.Origin)
	if c.Origin == "" || err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.Path != "" {
		errs = append(errs, "APP_ORIGIN must be the public origin, e.g. https://koinedidasko.com (no path)")
	}
	if len(c.Secret) < 32 {
		errs = append(errs, "APP_SECRET must be at least 32 characters")
	}
	switch c.MailDriver {
	case "resend":
		if c.ResendAPIKey == "" || c.MailFrom == "" {
			errs = append(errs, "MAIL_DRIVER=resend needs RESEND_API_KEY and MAIL_FROM")
		}
	case "dev":
	default:
		errs = append(errs, "MAIL_DRIVER must be resend or dev")
	}
	if production {
		if u != nil && u.Scheme != "https" {
			errs = append(errs, "APP_ORIGIN must be https in production")
		}
		if c.MailDriver != "resend" {
			errs = append(errs, "the dev mail sink is not allowed in production")
		}
		if c.TestHooks {
			errs = append(errs, "KOINE_TEST_HOOKS is not allowed in production")
		}
		if !c.SecureCookies {
			errs = append(errs, "GOMBIT_COOKIE_SECURE must be true in production")
		}
		if strings.Contains(c.Secret, "dev-only") {
			errs = append(errs, "APP_SECRET is a development placeholder")
		}
	}
	if len(errs) > 0 {
		return c, errors.New("configuration: " + strings.Join(errs, "; "))
	}
	return c, nil
}

// AllowedOrigins are the origins accepted on state-changing requests.
func (c Config) AllowedOrigins(httpAddr string) []string {
	out := append([]string{c.Origin}, c.ExtraOrigins...)
	if !c.Production {
		port := strings.TrimPrefix(httpAddr, ":")
		for _, h := range []string{"127.0.0.1", "localhost"} {
			out = append(out, fmt.Sprintf("http://%s:%s", h, port), fmt.Sprintf("http://%s:5173", h))
		}
	}
	return out
}
