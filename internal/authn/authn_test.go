package authn

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNormalizeEmail(t *testing.T) {
	for in, want := range map[string]string{"  Ana.Silva@Example.ORG ": "ana.silva@example.org", "a+tag@sub.example.com": "a+tag@sub.example.com"} {
		d, n, err := NormalizeEmail(in)
		if err != nil || n != want || d != strings.TrimSpace(in) {
			t.Errorf("NormalizeEmail(%q) = %q %q %v", in, d, n, err)
		}
	}
	for _, bad := range []string{"", "a@b", "no-at.example.com", "a @b.com", "a@b.com, c@d.com", "Name <a@b.com>", "a@.com", "a@b.", "@b.com", strings.Repeat("a", 250) + "@b.com", "a@b.com\r\nBcc: x@y.com"} {
		if _, _, err := NormalizeEmail(bad); err == nil {
			t.Errorf("NormalizeEmail(%q) accepted", bad)
		}
	}
}

func TestTokensAreLongRandomAndStoredHashed(t *testing.T) {
	a, ha, _ := newToken()
	b, hb, _ := newToken()
	if a == b || len(a) < 43 || ha == hb || ha == a || len(ha) != 64 || HashToken(a) != ha {
		t.Fatalf("token %q hash %q", a, ha)
	}
}

func TestResendMailerSendsNoSecretsAndReportsOnlyStatus(t *testing.T) {
	var got map[string]any
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	m := &ResendMailer{APIKey: "re_test_key", From: "Koine <login@example.org>", LinkTTL: 15 * time.Minute, Endpoint: srv.URL}
	link := "https://koine.example/auth/confirm#token=abc"
	if err := m.SendMagicLink(context.Background(), "learner@example.org", link); err != nil {
		t.Fatal(err)
	}
	text, _ := got["text"].(string)
	if auth != "Bearer re_test_key" || got["from"] != m.From || !strings.Contains(text, link) || !strings.Contains(text, "15 minutes") || !strings.Contains(text, "only the newest one works") {
		t.Fatalf("payload: %v", got)
	}
	if _, hasHTML := got["html"]; hasHTML {
		t.Error("plain text only: an HTML body invites link rewriting")
	}
	// A provider failure is reported by status only: never the recipient or the link.
	fail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"message":"invalid to: learner@example.org"}`))
	}))
	defer fail.Close()
	m.Endpoint = fail.URL
	err := m.SendMagicLink(context.Background(), "learner@example.org", link)
	if err == nil || strings.Contains(err.Error(), "learner@") || strings.Contains(err.Error(), "token") || safeReason(err) != "provider status 422" {
		t.Fatalf("error = %v", err)
	}
}

func TestDevMailerKeepsOnlyTheNewestLink(t *testing.T) {
	m := NewDevMailer()
	_ = m.SendMagicLink(context.Background(), "A@Example.org", "one")
	_ = m.SendMagicLink(context.Background(), "a@example.org", "two")
	if l, ok := m.Link("a@EXAMPLE.org"); !ok || l != "two" || m.Sent() != 2 {
		t.Fatalf("link %q sent %d", l, m.Sent())
	}
	if _, ok := m.Link("other@example.org"); ok {
		t.Error("link for an address that got no mail")
	}
}
