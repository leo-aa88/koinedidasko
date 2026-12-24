package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gombit-dev/gombit/config"
	"github.com/gombit-dev/gombit/database"

	"github.com/leo-aa88/koinedidasko/internal/app"
	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/authn"
)

// The wiring of internal/seo: outside production nothing is indexed; in
// production (preview mode included) crawling is open, other hosts redirect,
// and the probes that CI and Fly call on those hosts still answer.
func TestSearchEngineFilesAreWired(t *testing.T) {
	c := newClient(t)
	if r := c.do(http.MethodGet, "/robots.txt", nil); r.Status != 200 || !strings.Contains(string(r.Raw), "Disallow: /\n") {
		t.Fatalf("outside production: %d %s", r.Status, r.Raw)
	}
	if r := c.do(http.MethodGet, "/sitemap.xml", nil); r.Status != 200 || !strings.Contains(string(r.Raw), "<loc>"+testOrigin+"/sources</loc>") {
		t.Fatalf("sitemap: %d %s", r.Status, r.Raw)
	}
	if r := c.do(http.MethodGet, "/api/v1/sources", nil); r.Header.Get("X-Robots-Tag") != "noindex" {
		t.Fatal("API answers must be noindex")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(cfg.Database)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	prod, err := app.Build(cfg, appconfig.Config{Production: true, Staging: true, Origin: testOrigin, Secret: strings.Repeat("p", 40),
		EmailLimit: 3, IPLimit: 10}, db, bundle, authn.NewDevMailer())
	if err != nil {
		t.Fatal(err)
	}
	get := func(url string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		prod.Framework.Router().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec
	}
	if rec := get(testOrigin + "/robots.txt"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "\nAllow: /\n") {
		t.Fatalf("production robots.txt: %d %s", rec.Code, rec.Body)
	}
	if rec := get("https://app.fly.test/sources"); rec.Code != 301 || rec.Header().Get("Location") != testOrigin+"/sources" {
		t.Fatalf("other host: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	for _, path := range []string{"/livez", "/readyz", "/healthz"} {
		if rec := get("https://app.fly.test" + path); rec.Code != 200 {
			t.Errorf("%s on another host: %d", path, rec.Code)
		}
	}
}
