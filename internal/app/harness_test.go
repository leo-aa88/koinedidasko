package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/gombit-dev/gombit/config"
	"github.com/gombit-dev/gombit/database"
	"github.com/google/uuid"
	"gorm.io/gorm"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/app"
	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/authn"
	"github.com/leo-aa88/koinedidasko/internal/content"
)

// These tests need PostgreSQL: set TEST_DATABASE_URL to a database the suite
// may wipe. Without it they are skipped (and say so), never silently passed.

const testOrigin = "https://koine.test"

var (
	env *testEnv
	// asServed is the app as a learner gets it, without draft sections. env
	// shows them, so that they are tested while they are written.
	asServed *testEnv
	bundle   *content.Bundle
)

type testEnv struct {
	app  *app.App
	srv  *httptest.Server
	db   *gorm.DB
	mail *authn.DevMailer
}

func TestMain(m *testing.M) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		// Tests that need PostgreSQL skip themselves (visibly) through needDB;
		// the few that do not still run.
		fmt.Println("NOTE internal/app: TEST_DATABASE_URL is not set; PostgreSQL integration tests will be SKIPPED")
		os.Exit(m.Run())
	}
	code, err := runMain(m, dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration setup:", err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runMain(m *testing.M, dsn string) (int, error) {
	for k, v := range map[string]string{"GOMBIT_ENV": "test", "GOMBIT_DATABASE_DRIVER": "postgres", "GOMBIT_DATABASE_DSN": dsn,
		"GOMBIT_COOKIE_SECURE": "false", "GOMBIT_HTTP_ADDR": ":0", "GOMBIT_DOCS_ENABLED": "false", "GOMBIT_LOG_LEVEL": "error", "GOMBIT_JWT_SECRET": ""} {
		os.Setenv(k, v)
	}
	cfg, err := config.Load()
	if err != nil {
		return 0, err
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	// The real, committed migration SQL on an empty database.
	if err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public;").Error; err != nil {
		return 0, err
	}
	files, _ := filepath.Glob("../../database/migrations/*.sql")
	sort.Strings(files)
	if len(files) == 0 {
		return 0, fmt.Errorf("no migration files found")
	}
	for _, f := range files {
		sql, err := os.ReadFile(f)
		if err != nil {
			return 0, err
		}
		if err := db.Exec(string(sql)).Error; err != nil {
			return 0, fmt.Errorf("%s: %w", f, err)
		}
	}
	bundle, err = content.Load(contentfs.Bundle())
	if err != nil {
		return 0, err
	}
	ac := appconfig.Config{Origin: testOrigin, Secret: strings.Repeat("s", 40), MailDriver: "dev", TestHooks: true,
		TrustFlyClientIP: true, EmailLimit: 3, IPLimit: 10}
	if asServed, err = newEnv(cfg, db, ac); err != nil {
		return 0, err
	}
	defer asServed.srv.Close()
	ac.ShowDrafts = true
	if env, err = newEnv(cfg, db, ac); err != nil {
		return 0, err
	}
	defer env.srv.Close()
	return m.Run(), nil
}

func newEnv(cfg config.Config, db *database.DB, ac appconfig.Config) (*testEnv, error) {
	mail := authn.NewDevMailer()
	a, err := app.Build(cfg, ac, db, bundle, mail)
	if err != nil {
		return nil, err
	}
	return &testEnv{app: a, srv: httptest.NewServer(a.Framework.Router()), db: db.DB, mail: mail}, nil
}

// client is one browser: its own cookie jar and client address.
type client struct {
	t      *testing.T
	e      *testEnv
	http   *http.Client
	ip     string
	origin string
	noCSRF bool
}

func needDB(t *testing.T) {
	t.Helper()
	if env == nil {
		t.Skip("needs PostgreSQL: set TEST_DATABASE_URL")
	}
}

func newClient(t *testing.T) *client {
	t.Helper()
	needDB(t)
	jar, _ := cookiejar.New(nil)
	return &client{t: t, e: env, http: &http.Client{Jar: jar}, ip: "10." + fmt.Sprint(uuid.New().ID()%250) + "." + fmt.Sprint(uuid.New().ID()%250) + "." + fmt.Sprint(uuid.New().ID()%250), origin: testOrigin}
}

func (c *client) cookie(name string) string {
	u, _ := url.Parse(c.e.srv.URL)
	for _, ck := range c.http.Jar.Cookies(u) {
		if ck.Name == name {
			return ck.Value
		}
	}
	return ""
}

type resp struct {
	Status int
	Raw    []byte
	Header http.Header
}

type envelope[T any] struct {
	Data  T `json:"data"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *client) do(method, path string, body any) resp {
	c.t.Helper()
	if method != http.MethodGet && c.cookie("gombit_csrf") == "" && !c.noCSRF {
		c.do(http.MethodGet, "/api/v1/auth/csrf", nil)
	}
	var rd io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.e.srv.URL+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	req.Header.Set("Fly-Client-IP", c.ip)
	if method != http.MethodGet && !c.noCSRF {
		req.Header.Set("X-CSRF-Token", c.cookie("gombit_csrf"))
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return resp{Status: res.StatusCode, Raw: raw, Header: res.Header}
}

func decode[T any](t *testing.T, r resp) T {
	t.Helper()
	var e envelope[T]
	if err := json.Unmarshal(r.Raw, &e); err != nil {
		t.Fatalf("decode %d %s: %v", r.Status, r.Raw, err)
	}
	return e.Data
}

func (r resp) code() string {
	var e envelope[json.RawMessage]
	_ = json.Unmarshal(r.Raw, &e)
	return e.Error.Code
}

func want(t *testing.T, r resp, status int) resp {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d: %s", r.Status, status, r.Raw)
	}
	return r
}

func newEmail() string { return "learner-" + uuid.NewString()[:13] + "@example.org" }

// requestLink asks for a link and returns the token from the fake mailbox.
func (c *client) requestLink(email string) string {
	c.t.Helper()
	want(c.t, c.do("POST", "/api/v1/auth/link", map[string]string{"email": email}), 202)
	link, ok := c.e.mail.Link(email)
	if !ok {
		c.t.Fatalf("no mail for %s", email)
	}
	_, token, found := strings.Cut(link, "#token=")
	if !found || !strings.HasPrefix(link, testOrigin+"/auth/confirm#token=") {
		c.t.Fatalf("link %q is not origin + /auth/confirm#token=…", link)
	}
	return token
}

func (c *client) signIn(email string) {
	c.t.Helper()
	want(c.t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": c.requestLink(email)}), 200)
}

func signedIn(t *testing.T) (*client, string) {
	t.Helper()
	c, email := newClient(t), newEmail()
	c.signIn(email)
	return c, email
}

func count(t *testing.T, query string, args ...any) int {
	t.Helper()
	needDB(t)
	var n int64
	if err := env.db.Raw(query, args...).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func userID(t *testing.T, email string) string {
	t.Helper()
	var id string
	if err := env.db.Raw("SELECT id FROM users WHERE email_normalized = ?", strings.ToLower(email)).Scan(&id).Error; err != nil || id == "" {
		t.Fatalf("no user for %s (%v)", email, err)
	}
	return id
}
