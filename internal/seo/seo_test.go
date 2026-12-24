package seo

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gin-gonic/gin"
	"github.com/gombit-dev/gombit/framework"
)

const origin = "https://koine.test"

// server is the real framework serving the real HTML shell with this package
// in front of it, as internal/app wires it.
func server(t *testing.T, production bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	index, err := os.ReadFile("../../frontend/index.html")
	if err != nil {
		t.Fatal(err)
	}
	fw, err := framework.New(framework.WithEmbeddedFrontend(fstest.MapFS{
		"index.html":    {Data: index},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}))
	if err != nil {
		t.Fatal(err)
	}
	site := New(Config{Origin: origin, ExtraOrigins: []string{"https://extra.test"}, APIPrefix: "/api/v1", Production: production})
	r := fw.Router()
	r.Use(site.Middleware())
	r.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/api/v1/thing", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	r.GET("/panics", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		_, _ = c.Writer.WriteString("half a page")
		panic("boom")
	})
	site.Register(r)
	return r
}

func ask(r http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	if strings.HasPrefix(target, "/") {
		target = origin + target
	}
	r.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestSitemapListsThePublicPages(t *testing.T) {
	r := server(t, true)
	// The Host header must not reach the file.
	rec := ask(r, http.MethodGet, "https://extra.test/sitemap.xml")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/xml; charset=utf-8" {
		t.Fatalf("sitemap: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var doc struct {
		XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		Locs    []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	want := []string{origin + "/", origin + "/sources", origin + "/privacy", origin + "/terms"}
	if !slices.Equal(doc.Locs, want) {
		t.Fatalf("sitemap lists %v, want %v", doc.Locs, want)
	}
	if rec := ask(r, http.MethodHead, "/sitemap.xml"); rec.Code != http.StatusOK {
		t.Fatalf("HEAD sitemap: %d", rec.Code)
	}
}

func TestRobotsAllowsOnlyProduction(t *testing.T) {
	for production, rule := range map[bool]string{true: "Allow: /", false: "Disallow: /"} {
		rec := ask(server(t, production), http.MethodGet, "/robots.txt")
		if ct := rec.Header().Get("Content-Type"); rec.Code != http.StatusOK || ct != "text/plain; charset=utf-8" {
			t.Fatalf("robots: %d %q", rec.Code, ct)
		}
		if want := "User-agent: *\n" + rule + "\n\nSitemap: " + origin + "/sitemap.xml\n"; rec.Body.String() != want {
			t.Fatalf("production=%v: robots.txt is %q", production, rec.Body.String())
		}
	}
}

func TestIndexingRules(t *testing.T) {
	prod, dev := server(t, true), server(t, false)
	for _, tc := range []struct {
		path   string
		status int
		index  bool
	}{
		{"/", 200, true}, {"/sources", 200, true}, {"/privacy", 200, true}, {"/terms/", 200, true}, {"/Sources", 200, true},
		{"/assets/app.js", 200, true}, {"/robots.txt", 200, true}, {"/sitemap.xml", 200, true},
		{"/learn", 200, false}, {"/learn/lesson/s1-act-1", 200, false}, {"/verbs/eimi", 200, false}, {"/auth/confirm", 200, false},
		{"/api/v1/thing", 200, false}, {"/api/v1/none", 404, false},
		{"/no-such-page", 404, false}, {"/learn/lesson", 404, false}, {"/sources/more", 404, false}, {"/assets/gone.js", 404, false},
	} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if method == http.MethodHead && tc.path == "/api/v1/thing" {
				continue // registered for GET only
			}
			rec := ask(prod, method, tc.path)
			if indexed := rec.Header().Get("X-Robots-Tag") == ""; rec.Code != tc.status || indexed != tc.index {
				t.Errorf("%s %s: status %d, indexable %v; want %d, %v", method, tc.path, rec.Code, indexed, tc.status, tc.index)
			}
			if rec := ask(dev, method, tc.path); rec.Code != tc.status || rec.Header().Get("X-Robots-Tag") != "noindex" {
				t.Errorf("outside production %s %s: status %d, X-Robots-Tag %q", method, tc.path, rec.Code, rec.Header().Get("X-Robots-Tag"))
			}
		}
	}
}

func TestPublicPagesCarryTheirOwnHead(t *testing.T) {
	r := server(t, true)
	seen := map[string]bool{}
	for _, p := range Pages {
		rec := ask(r, http.MethodGet, p.Path)
		body := rec.Body.String()
		title := p.Title + " · Koine Didasko"
		for _, want := range []string{
			"<title>" + title + "</title>",
			`<meta name="description" content="` + html.EscapeString(p.Description) + `" />`,
			`<link rel="canonical" href="` + origin + p.Path + `" />`,
			`<meta property="og:title" content="` + title + `" />`,
			`<meta property="og:url" content="` + origin + p.Path + `" />`,
			`<meta property="og:image" content="` + origin + `/og.png" />`,
			`<meta name="gombit-api-prefix" content="/api/v1" />`, // the framework's own edit survives
		} {
			if strings.Count(body, want) != 1 {
				t.Errorf("%s: want exactly one %s", p.Path, want)
			}
		}
		if strings.Count(body, "<title>") != 1 || strings.Count(body, `name="description"`) != 1 {
			t.Errorf("%s: the shell's own title or description is still there", p.Path)
		}
		if got := rec.Header().Get("Content-Length"); got != strconv.Itoa(rec.Body.Len()) {
			t.Errorf("%s: Content-Length %s for %d bytes", p.Path, got, rec.Body.Len())
		}
		if !strings.Contains(rec.Header().Get("Content-Security-Policy"), "script-src 'self'") {
			t.Errorf("%s: lost the framework's security policy", p.Path)
		}
		if seen[p.Title] || seen[p.Description] || len(p.Description) > 160 {
			t.Errorf("%s: title and description must be its own, and the description at most 160 bytes", p.Path)
		}
		seen[p.Title], seen[p.Description] = true, true
		data := regexp.MustCompile(`<script type="application/ld\+json">(.*)</script>`).FindStringSubmatch(body)
		if (p.Path == "/") != (data != nil) || (data != nil && !json.Valid([]byte(data[1]))) {
			t.Errorf("%s: structured data belongs on the home page, as valid JSON", p.Path)
		}
	}
	if body := ask(r, http.MethodGet, "/learn").Body.String(); strings.Contains(body, "canonical") || strings.Contains(body, "og:") {
		t.Error("a learner's page must not carry a public page's tags")
	}
}

func TestOtherHostsLeadToTheOneAddress(t *testing.T) {
	prod := server(t, true)
	for target, want := range map[string]string{
		"https://app.fly.test/":                     origin + "/",
		"https://app.fly.test/verbs/%CE%BB?a=1&b=2": origin + "/verbs/%CE%BB?a=1&b=2",
		"https://app.fly.test//evil.test/x":         origin + "//evil.test/x",
	} {
		if rec := ask(prod, http.MethodGet, target); rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != want {
			t.Errorf("%s: %d to %q, want 301 to %q", target, rec.Code, rec.Header().Get("Location"), want)
		}
	}
	// CI and Fly probe the app on its fly.dev and internal addresses.
	for _, target := range []string{"https://app.fly.test/livez", "https://app.fly.test/readyz", "https://app.fly.test/healthz",
		"https://app.fly.test/api/v1/thing", "https://extra.test/", "https://KOINE.test/"} {
		if rec := ask(prod, http.MethodGet, target); rec.Code != http.StatusOK {
			t.Errorf("%s: %d, want 200", target, rec.Code)
		}
	}
	if rec := ask(server(t, false), http.MethodGet, "http://127.0.0.1:8099/"); rec.Code != http.StatusOK {
		t.Errorf("outside production no host is redirected: %d", rec.Code)
	}
}

func TestAPanicStillGetsAnAnswer(t *testing.T) {
	rec := ask(server(t, true), http.MethodGet, "/panics")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "half a page") || !json.Valid(rec.Body.Bytes()) {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
}

// A route missing here would answer 404 for a page that exists.
func TestRoutesMatchTheRouter(t *testing.T) {
	src, err := os.ReadFile("../../frontend/src/app/router.tsx")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/"} // the index route
	for _, m := range regexp.MustCompile(`\bpath="([^"]+)"`).FindAllStringSubmatch(string(src), -1) {
		if m[1] != "*" {
			want = append(want, "/"+m[1])
		}
	}
	have := slices.Clone(appRoutes)
	for _, p := range Pages {
		have = append(have, p.Path)
	}
	slices.Sort(want)
	slices.Sort(have)
	if !slices.Equal(have, want) {
		t.Fatalf("internal/seo/pages.go and router.tsx differ:\n have %v\n want %v", have, want)
	}
}
