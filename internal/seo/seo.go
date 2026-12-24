// Package seo tells search engines and link previews what the site is: the
// sitemap, robots.txt, which pages may be indexed, one address per page, a
// real 404, and each public page's title and description in the served HTML.
//
// The framework answers every unknown GET with the same HTML shell and status
// 200. The middleware here corrects that answer on its way out, so the
// framework's security headers and API-prefix injection stay in one place.
package seo

import (
	"bytes"
	"encoding/xml"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Config says where the site lives.
type Config struct {
	// Origin is the public origin. Every address is built from it, never from
	// the Host header.
	Origin string
	// ExtraOrigins are other origins the site is deliberately served on.
	ExtraOrigins []string
	APIPrefix    string
	// Production is the one deployment search engines may index. Anywhere else
	// everything is noindex and no host is redirected.
	Production bool
}

// Site serves the discovery files and corrects the HTML shell.
type Site struct {
	cfg     Config
	hosts   map[string]bool
	heads   map[string]head
	sitemap []byte
	robots  []byte
}

// New prepares everything that does not depend on the request.
func New(cfg Config) *Site {
	s := &Site{cfg: cfg, hosts: map[string]bool{}, heads: map[string]head{}}
	for _, o := range append([]string{cfg.Origin}, cfg.ExtraOrigins...) {
		if u, err := url.Parse(o); err == nil && u.Host != "" {
			s.hosts[strings.ToLower(u.Host)] = true
		}
	}
	var b bytes.Buffer
	b.WriteString(xml.Header + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range Pages {
		s.heads[p.Path] = newHead(p, cfg.Origin)
		b.WriteString("  <url><loc>")
		_ = xml.EscapeText(&b, []byte(cfg.Origin+p.Path)) // a Buffer never fails
		b.WriteString("</loc></url>\n")
	}
	b.WriteString("</urlset>\n")
	s.sitemap = b.Bytes()
	// Production blocks nothing here. A crawler renders /sources through the
	// API, and it can only see a noindex header on a page it may fetch.
	rule := "Disallow: /"
	if cfg.Production {
		rule = "Allow: /"
	}
	s.robots = []byte("User-agent: *\n" + rule + "\n\nSitemap: " + cfg.Origin + "/sitemap.xml\n")
	return s
}

// Register adds /sitemap.xml and /robots.txt.
func (s *Site) Register(router *gin.Engine) {
	methods := []string{http.MethodGet, http.MethodHead}
	router.Match(methods, "/sitemap.xml", func(c *gin.Context) { c.Data(http.StatusOK, "application/xml; charset=utf-8", s.sitemap) })
	router.Match(methods, "/robots.txt", func(c *gin.Context) { c.Data(http.StatusOK, "text/plain; charset=utf-8", s.robots) })
}

// Middleware applies the indexing rules to everything registered after it and
// to the HTML shell. The framework's own probes (/livez, /readyz) are
// registered earlier and never pass through it.
func (s *Site) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Next()
			return
		}
		path := c.Request.URL.Path
		api := path == s.cfg.APIPrefix || strings.HasPrefix(path, s.cfg.APIPrefix+"/")
		if !s.cfg.Production || api {
			noindex(c.Writer)
		}
		if api || path == "/healthz" {
			c.Next()
			return
		}
		if s.cfg.Production && !s.hosts[strings.ToLower(c.Request.Host)] && strings.HasPrefix(path, "/") {
			target := s.cfg.Origin + c.Request.URL.EscapedPath()
			if q := c.Request.URL.RawQuery; q != "" {
				target += "?" + q
			}
			c.Redirect(http.StatusMovedPermanently, target)
			c.Abort()
			return
		}

		out := c.Writer
		shell := &shellWriter{ResponseWriter: out}
		c.Writer = shell
		// Also after a panic, so that the recovery's answer is not held back.
		defer func() { c.Writer = out }()
		c.Next()
		if out.Written() || !isHTML(out.Header()) {
			return
		}
		s.finish(out, c.Request.Method, path, shell.body.Bytes())
	}
}

// finish sends a held-back HTML answer with the status, headers and tags its
// path calls for.
func (s *Site) finish(out gin.ResponseWriter, method, path string, body []byte) {
	page, known := lookup(path)
	status := out.Status()
	if status == http.StatusOK && !known {
		status = http.StatusNotFound
	}
	if page == nil {
		noindex(out)
	} else {
		body = s.heads[page.Path].apply(body)
	}
	out.WriteHeader(status)
	if method == http.MethodHead {
		// The framework gives a HEAD answer the length of the unedited shell.
		out.Header().Del("Content-Length")
		out.WriteHeaderNow()
		return
	}
	out.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = out.Write(body)
}

func noindex(w http.ResponseWriter) { w.Header().Set("X-Robots-Tag", "noindex") }

func isHTML(h http.Header) bool {
	t, _, err := mime.ParseMediaType(h.Get("Content-Type"))
	return err == nil && t == "text/html"
}

// shellWriter holds back an HTML body and lets every other answer through.
type shellWriter struct {
	gin.ResponseWriter
	body bytes.Buffer
}

func (w *shellWriter) holds() bool { return !w.Written() && isHTML(w.Header()) }

func (w *shellWriter) WriteHeaderNow() {
	if !w.holds() {
		w.ResponseWriter.WriteHeaderNow()
	}
}

func (w *shellWriter) Write(b []byte) (int, error) {
	if w.holds() {
		return w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *shellWriter) WriteString(s string) (int, error) {
	if w.holds() {
		return w.body.WriteString(s)
	}
	return w.ResponseWriter.WriteString(s)
}
