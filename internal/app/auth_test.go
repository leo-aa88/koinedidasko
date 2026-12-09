package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/leo-aa88/koinedidasko/internal/api"
	"github.com/leo-aa88/koinedidasko/internal/authn"
)

func TestMigrationsCreateEveryTable(t *testing.T) {
	for _, table := range []string{"users", "magic_links", "auth_sessions", "auth_rate_limits", "lesson_progresses", "user_lexemes", "user_concepts",
		"learning_sessions", "session_items", "attempts", "review_targets", "target_evidences", "xp_events", "activity_days", "achievements"} {
		if count(t, "SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = ?", table) != 1 {
			t.Errorf("table %s is missing after applying the migrations to an empty database", table)
		}
	}
}

func TestSignInCreatesUserOnlyOnConfirmation(t *testing.T) {
	c, email := newClient(t), newEmail()
	token := c.requestLink(email)
	if count(t, "SELECT count(*) FROM users WHERE email_normalized = ?", email) != 0 {
		t.Fatal("a user row exists before the link was confirmed")
	}
	// Only the SHA-256 of the token is stored.
	if count(t, "SELECT count(*) FROM magic_links WHERE token_hash = ?", token) != 0 ||
		count(t, "SELECT count(*) FROM magic_links WHERE token_hash = ?", authn.HashToken(token)) != 1 {
		t.Fatal("the link token must be stored only as its hash")
	}
	want(t, c.do("GET", "/api/v1/me", nil), 401)
	r := want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": token}), 200)
	if strings.Contains(string(r.Raw), token) || strings.Contains(string(r.Raw), c.cookie("kd_session")) {
		t.Fatal("a token leaked into the response body")
	}
	sc := r.Header.Get("Set-Cookie")
	for _, attr := range []string{"kd_session=", "HttpOnly", "SameSite=Lax", "Path=/"} {
		if !strings.Contains(sc, attr) {
			t.Errorf("session cookie lacks %s: %s", attr, sc)
		}
	}
	if strings.Contains(sc, "Domain=") {
		t.Errorf("session cookie must not set Domain: %s", sc)
	}
	me := decode[api.MeView](t, want(t, c.do("GET", "/api/v1/me", nil), 200))
	if me.User.Email != email || me.User.DailyGoal != 1 {
		t.Fatalf("unexpected user: %+v", me.User)
	}
	if count(t, "SELECT count(*) FROM auth_sessions WHERE token_hash = ?", c.cookie("kd_session")) != 0 {
		t.Fatal("the session token must be stored only as its hash")
	}
}

func TestSecureCookieUsesHostPrefix(t *testing.T) {
	a := &api.API{}
	a.Cfg.SecureCookies = true
	if a.CookieName() != "__Host-kd_session" {
		t.Fatalf("secure cookie name = %q", a.CookieName())
	}
}

func TestLinkIsSingleUse(t *testing.T) {
	c, email := newClient(t), newEmail()
	token := c.requestLink(email)
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": token}), 200)
	other := newClient(t)
	r := want(t, other.do("POST", "/api/v1/auth/confirm", map[string]string{"token": token}), 401)
	if r.code() != "authentication" {
		t.Fatalf("replay code = %q", r.code())
	}
	want(t, other.do("GET", "/api/v1/me", nil), 401)
}

func TestLinkExpiresAfterFifteenMinutes(t *testing.T) {
	c, email := newClient(t), newEmail()
	token := c.requestLink(email)
	env.app.Clock.Advance(16 * time.Minute)
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": token}), 401)
	if count(t, "SELECT count(*) FROM users WHERE email_normalized = ?", email) != 0 {
		t.Fatal("an expired link created a user")
	}
}

func TestInvalidTokensAreRejectedGenerically(t *testing.T) {
	c := newClient(t)
	for _, tok := range []string{strings.Repeat("x", 43), strings.Repeat("A", 20)} {
		r := want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": tok}), 401)
		if !strings.Contains(string(r.Raw), "invalid, expired or already used") {
			t.Fatalf("message should be generic: %s", r.Raw)
		}
	}
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": "short"}), 422)
}

func TestNewestLinkInvalidatesOlderOnes(t *testing.T) {
	c, email := newClient(t), newEmail()
	first := c.requestLink(email)
	second := c.requestLink(email)
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": first}), 401)
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": second}), 200)
}

// A mail scanner or link preview fetches the URL with GET. The token lives in
// the fragment, which is never sent, and nothing but an explicit POST
// consumes a token.
func TestGETScannersDoNotConsumeTheLink(t *testing.T) {
	c, email := newClient(t), newEmail()
	token := c.requestLink(email)
	scanner := newClient(t)
	scanner.origin = ""
	for _, path := range []string{"/auth/confirm", "/auth/confirm?token=" + token, "/api/v1/auth/confirm?token=" + token, "/api/v1/auth/confirm"} {
		r := scanner.do("GET", path, nil)
		if r.Status == 200 && strings.Contains(string(r.Raw), "\"data\"") && strings.Contains(path, "/api/") {
			t.Fatalf("GET %s must not be a confirmation endpoint: %d", path, r.Status)
		}
	}
	if count(t, "SELECT count(*) FROM magic_links WHERE token_hash = ? AND consumed_at IS NULL", authn.HashToken(token)) != 1 {
		t.Fatal("a GET consumed the link")
	}
	want(t, c.do("POST", "/api/v1/auth/confirm", map[string]string{"token": token}), 200)
}

func TestStateChangesNeedCSRFTokenAndOrigin(t *testing.T) {
	c, _ := signedIn(t)
	body := map[string]any{"dailyGoal": 2}

	noToken := *c
	noToken.noCSRF = true
	if r := want(t, noToken.do("PATCH", "/api/v1/me", body), 403); !strings.Contains(string(r.Raw), "csrf") {
		t.Fatalf("expected a CSRF rejection: %s", r.Raw)
	}
	wrongOrigin := *c
	wrongOrigin.origin = "https://evil.example"
	want(t, wrongOrigin.do("PATCH", "/api/v1/me", body), 403)
	noOrigin := *c
	noOrigin.origin = ""
	want(t, noOrigin.do("PATCH", "/api/v1/me", body), 403)
	lookalike := *c
	lookalike.origin = testOrigin + ".evil.example"
	want(t, lookalike.do("PATCH", "/api/v1/me", body), 403)

	me := decode[api.MeView](t, want(t, c.do("GET", "/api/v1/me", nil), 200))
	if me.User.DailyGoal != 1 {
		t.Fatal("a rejected request changed state")
	}
	me = decode[api.MeView](t, want(t, c.do("PATCH", "/api/v1/me", body), 200))
	if me.User.DailyGoal != 2 {
		t.Fatal("a valid request did not change state")
	}
	// A link request is a state change too: it needs the token even signed out.
	anon := newClient(t)
	anon.noCSRF = true
	want(t, anon.do("POST", "/api/v1/auth/link", map[string]string{"email": newEmail()}), 403)
}

func TestLinkRequestsAreRateLimitedWithoutEnumeration(t *testing.T) {
	existing := newEmail()
	newClient(t).signIn(existing)

	// Same neutral answer for an address with and without an account.
	c := newClient(t)
	a := want(t, c.do("POST", "/api/v1/auth/link", map[string]string{"email": existing}), 202)
	b := want(t, c.do("POST", "/api/v1/auth/link", map[string]string{"email": newEmail()}), 202)
	if string(a.Raw) != string(b.Raw) {
		t.Fatalf("responses differ: %s vs %s", a.Raw, b.Raw)
	}
	want(t, c.do("POST", "/api/v1/auth/link", map[string]string{"email": "not-an-email"}), 422)

	// Per email: 3 per window. The 4th is still answered 202 but sends nothing.
	email := newEmail()
	for i := 0; i < 3; i++ {
		want(t, newClient(t).do("POST", "/api/v1/auth/link", map[string]string{"email": email}), 202)
	}
	sent := env.mail.Sent()
	want(t, newClient(t).do("POST", "/api/v1/auth/link", map[string]string{"email": strings.ToUpper(email)}), 202)
	if env.mail.Sent() != sent {
		t.Fatal("the email-level limit did not stop a 4th message")
	}
	// Per client address: 10 per window, then 429.
	flood := newClient(t)
	for i := 0; i < 10; i++ {
		want(t, flood.do("POST", "/api/v1/auth/link", map[string]string{"email": newEmail()}), 202)
	}
	r := want(t, flood.do("POST", "/api/v1/auth/link", map[string]string{"email": newEmail()}), 429)
	if r.code() != "rate_limited" {
		t.Fatalf("code = %q", r.code())
	}
	// Buckets are keyed hashes, never the address itself.
	if count(t, "SELECT count(*) FROM auth_rate_limits WHERE bucket LIKE ?", "%"+email+"%") != 0 {
		t.Fatal("a rate-limit bucket contains an email address")
	}
}

func TestLogoutRevokesTheSession(t *testing.T) {
	c, _ := signedIn(t)
	stolen := c.cookie("kd_session")
	want(t, c.do("POST", "/api/v1/auth/logout", nil), 200)
	want(t, c.do("GET", "/api/v1/me", nil), 401)
	// The old cookie value is dead server-side, not merely cleared client-side.
	req, _ := http.NewRequest("GET", env.srv.URL+"/api/v1/me", nil)
	req.AddCookie(&http.Cookie{Name: "kd_session", Value: stolen})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatalf("revoked session still works: %d", res.StatusCode)
	}
	want(t, c.do("POST", "/api/v1/auth/logout", nil), 200) // idempotent
}

func TestSessionIdleAndAbsoluteExpiry(t *testing.T) {
	idle, _ := signedIn(t)
	env.app.Clock.Advance(7*24*time.Hour + time.Hour)
	want(t, idle.do("GET", "/api/v1/me", nil), 401)

	// Used regularly, so never idle; the absolute limit of 30 days still ends it.
	active, _ := signedIn(t)
	for _, days := range []int{6, 6, 6, 6, 5} { // day 29
		env.app.Clock.Advance(time.Duration(days) * 24 * time.Hour)
		want(t, active.do("GET", "/api/v1/me", nil), 200)
	}
	env.app.Clock.Advance(2 * 24 * time.Hour) // day 31, idle for only 2 days
	want(t, active.do("GET", "/api/v1/me", nil), 401)
}

func TestSettingsValidation(t *testing.T) {
	c, _ := signedIn(t)
	want(t, c.do("PATCH", "/api/v1/me", map[string]any{"timezone": "Mars/Olympus"}), 422)
	want(t, c.do("PATCH", "/api/v1/me", map[string]any{"dailyGoal": 9}), 422)
	me := decode[api.MeView](t, want(t, c.do("PATCH", "/api/v1/me", map[string]any{"timezone": "America/Sao_Paulo"}), 200))
	if me.User.Timezone != "America/Sao_Paulo" || !me.User.TimezoneConfirmed {
		t.Fatalf("timezone not saved: %+v", me.User)
	}
}

func TestAccountDeletionNeedsConfirmationAndRecentSignIn(t *testing.T) {
	c, email := signedIn(t)
	passLesson(t, c, bundle.Lessons()[0].Lesson.ID) // create rows in every learner table
	uid := userID(t, email)
	want(t, c.do("DELETE", "/api/v1/me", map[string]string{"confirm": "yes"}), 422)

	env.app.Clock.Advance(20 * time.Minute)
	if r := want(t, c.do("DELETE", "/api/v1/me", map[string]string{"confirm": "DELETE"}), 403); !strings.Contains(string(r.Raw), "fresh sign-in link") {
		t.Fatalf("stale session should be told to re-authenticate: %s", r.Raw)
	}
	fresh := newClient(t)
	fresh.signIn(email)
	want(t, fresh.do("DELETE", "/api/v1/me", map[string]string{"confirm": "DELETE"}), 200)

	for _, table := range []string{"auth_sessions", "lesson_progresses", "user_lexemes", "user_concepts", "learning_sessions", "attempts", "review_targets",
		"target_evidences", "xp_events", "activity_days", "achievements"} {
		if n := count(t, "SELECT count(*) FROM "+table+" WHERE user_id = ?", uid); n != 0 {
			t.Errorf("%d row(s) left in %s after account deletion", n, table)
		}
	}
	if count(t, "SELECT count(*) FROM users WHERE id = ?", uid)+count(t, "SELECT count(*) FROM magic_links WHERE email_normalized = ?", email) != 0 {
		t.Error("user or link rows left after account deletion")
	}
	want(t, c.do("GET", "/api/v1/me", nil), 401) // the other session died with the account
	want(t, fresh.do("GET", "/api/v1/me", nil), 401)
}

func TestSecurityHeadersAndNoStore(t *testing.T) {
	c := newClient(t)
	r := c.do("GET", "/api/v1/sources", nil)
	if r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("X-Content-Type-Options") != "nosniff" ||
		!strings.Contains(r.Header.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("API security headers missing: %v", r.Header)
	}
	if h := c.do("GET", "/healthz", nil); h.Status != 200 || strings.Contains(string(h.Raw), "version") {
		t.Fatalf("healthz: %d %s", h.Status, h.Raw)
	}
	if h := c.do("GET", "/readyz", nil); h.Status != 200 {
		t.Fatalf("readyz: %d", h.Status)
	}
	for _, path := range []string{"/api/v1/curriculum", "/api/v1/progress", "/api/v1/review", "/api/v1/verbs", "/api/v1/lessons/s1-act-1", "/api/v1/sessions/" + "00000000-0000-0000-0000-000000000000"} {
		want(t, c.do("GET", path, nil), 401)
	}
}

// "Is anyone signed in?" is answered with 200 either way, so that a visitor's
// first page load makes no failed request. It reveals nothing without a valid
// session, and what it returns for one is exactly GET /me.
func TestSessionStateNeverFails(t *testing.T) {
	type state struct {
		Me *api.MeView `json:"me"`
	}
	anon := newClient(t)
	if s := decode[state](t, want(t, anon.do("GET", "/api/v1/auth/session", nil), 200)); s.Me != nil {
		t.Fatalf("a visitor is reported as signed in: %+v", s.Me)
	}
	if r := anon.do("GET", "/api/v1/auth/session", nil); r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("session state may be cached: %q", r.Header.Get("Cache-Control"))
	}
	// The protected resource still refuses a visitor.
	want(t, anon.do("GET", "/api/v1/me", nil), 401)

	c, email := signedIn(t)
	s := decode[state](t, want(t, c.do("GET", "/api/v1/auth/session", nil), 200))
	me := decode[api.MeView](t, want(t, c.do("GET", "/api/v1/me", nil), 200))
	if s.Me == nil || s.Me.User.ID != me.User.ID || s.Me.User.Email != email || s.Me.CanDeleteNow != me.CanDeleteNow || s.Me.ContentVersion != me.ContentVersion {
		t.Fatalf("session state %+v does not match /me %+v", s.Me, me)
	}
	// After signing out, and with a made-up cookie, it is a plain "nobody".
	want(t, c.do("POST", "/api/v1/auth/logout", nil), 200)
	if s := decode[state](t, want(t, c.do("GET", "/api/v1/auth/session", nil), 200)); s.Me != nil {
		t.Fatal("still reported as signed in after signing out")
	}
	req, _ := http.NewRequest("GET", env.srv.URL+"/api/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: "kd_session", Value: strings.Repeat("a", 64)})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var forged struct {
		Data state `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&forged); err != nil || res.StatusCode != 200 || forged.Data.Me != nil {
		t.Fatalf("a made-up session cookie: status %d, me %+v, err %v", res.StatusCode, forged.Data.Me, err)
	}
}
