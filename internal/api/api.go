// Package api is the HTTP surface (TDD §11): Huma-typed handlers registered
// on the Gombit app, from which the OpenAPI document and the TypeScript
// client are generated. Handlers are thin; rules live in the domain packages.
//
// Responses use the framework's envelope: {"data": …} on success and
// {"error": {code, message, fields?, request_id}} on failure.
package api

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/gombit-dev/gombit/contract"
	"go.uber.org/zap"

	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/authn"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/learning"
	"github.com/leo-aa88/koinedidasko/internal/store"
)

// Clock is a wall clock with an adjustable offset. The offset can only be
// changed through the test-hook endpoint, which production refuses to mount.
type Clock struct{ offset atomic.Int64 }

// Now returns the current (possibly shifted) UTC time.
func (c *Clock) Now() time.Time { return time.Now().UTC().Add(time.Duration(c.offset.Load())) }

// Advance shifts the clock forward by d.
func (c *Clock) Advance(d time.Duration) { c.offset.Add(int64(d)) }

// API holds the dependencies of the handlers.
type API struct {
	Cfg      appconfig.Config
	Auth     *authn.Service
	Learn    *learning.Service
	Bundle   *content.Bundle
	Clock    *Clock
	Log      *zap.Logger
	DevMail  *authn.DevMailer // nil unless the dev mail sink is active
	Prefix   string
	HTTPAddr string
}

type ctxKey struct{}

type principal struct {
	user    store.User
	session store.AuthSession
	token   string
}

// CookieName is "__Host-kd_session" whenever cookies are Secure. The __Host-
// prefix makes browsers refuse the cookie unless it is Secure, has Path=/
// and no Domain. Plain-HTTP development cannot use the prefix.
func (a *API) CookieName() string {
	if a.Cfg.SecureCookies {
		return "__Host-kd_session"
	}
	return "kd_session"
}

func (a *API) sessionCookie(value string, maxAge int) http.Cookie {
	return http.Cookie{Name: a.CookieName(), Value: value, Path: "/", MaxAge: maxAge, Secure: a.Cfg.SecureCookies, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

// clientIP is the address used for rate limiting. Forwarded headers are
// trusted only as configured: Fly's own Fly-Client-IP when enabled, else
// Gin's ClientIP, which honours GOMBIT_HTTP_TRUSTED_PROXIES.
func (a *API) clientIP(ctx huma.Context) string {
	if a.Cfg.TrustFlyClientIP {
		if ip := ctx.Header("Fly-Client-IP"); ip != "" {
			return ip
		}
	}
	defer func() { _ = recover() }()
	return humagin.Unwrap(ctx).ClientIP()
}

// requireUser authenticates the session cookie and stores the principal.
func (a *API) requireUser(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		cookie, err := huma.ReadCookie(ctx, a.CookieName())
		if err != nil || cookie.Value == "" {
			a.unauthenticated(api, ctx)
			return
		}
		user, sess, err := a.Auth.Authenticate(ctx.Context(), cookie.Value)
		if errors.Is(err, authn.ErrNoSession) {
			a.unauthenticated(api, ctx)
			return
		}
		if err != nil {
			a.Log.Error("auth: session lookup failed", zap.Error(err))
			a.write(api, ctx, contract.Internal("request failed"))
			return
		}
		next(huma.WithValue(ctx, ctxKey{}, principal{user: user, session: sess, token: cookie.Value}))
	}
}

func (a *API) unauthenticated(api huma.API, ctx huma.Context) {
	a.write(api, ctx, contract.Authentication("sign in to continue"))
}

func (a *API) write(api huma.API, ctx huma.Context, env *contract.ErrorEnvelope) {
	env = contract.WithContext(ctx.Context(), env)
	ctx.SetHeader("Content-Type", "application/json")
	ctx.SetHeader("Cache-Control", "no-store")
	ctx.SetStatus(env.GetStatus())
	_ = api.Marshal(ctx.BodyWriter(), "application/json", env)
}

func who(ctx context.Context) principal {
	p, _ := ctx.Value(ctxKey{}).(principal)
	return p
}

// fromDomain maps a domain error onto the contract's error categories.
// Unknown errors are logged and reported generically.
func (a *API) fromDomain(ctx context.Context, err error) error {
	var le *learning.Error
	if errors.As(err, &le) {
		switch le.Code {
		case learning.CodeNotFound:
			return contract.WithContext(ctx, contract.NotFound(le.Message))
		case learning.CodeForbidden:
			return contract.WithContext(ctx, contract.Authorization(le.Message))
		case learning.CodeConflict:
			return contract.WithContext(ctx, contract.Conflict(le.Message))
		case learning.CodeRateLimited:
			return contract.WithContext(ctx, contract.RateLimited(le.Message))
		default:
			return contract.WithContext(ctx, contract.Validation(le.Message, nil))
		}
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return contract.WithContext(ctx, contract.DependencyUnavailable("the request took too long; please try again"))
	}
	a.Log.Error("request failed", zap.Error(err))
	return contract.WithContext(ctx, contract.Internal("request failed"))
}

// OriginGuard rejects state-changing requests whose Origin (or, failing
// that, Referer) is not one of the configured origins. It complements the
// signed double-submit CSRF token: a request must pass both.
func OriginGuard(allowed []string) gin.HandlerFunc {
	ok := map[string]bool{}
	for _, o := range allowed {
		ok[o] = true
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}
		origin := c.GetHeader("Origin")
		if origin == "" {
			if ref := c.GetHeader("Referer"); ref != "" {
				for o := range ok {
					if len(ref) >= len(o) && ref[:len(o)] == o && (len(ref) == len(o) || ref[len(o)] == '/') {
						origin = o
					}
				}
			}
		}
		if !ok[origin] {
			env := contract.WithContext(c.Request.Context(), contract.Authorization("request origin not allowed"))
			c.AbortWithStatusJSON(env.GetStatus(), env)
			return
		}
		c.Next()
	}
}

// PrivacyHeaders marks API and auth responses as uncacheable and keeps the
// sign-in pages from sending any referrer. The header writer is wrapped
// because the framework sets its HTML headers when the page is written.
func PrivacyHeaders(apiPrefix string) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		isAPI := len(p) >= len(apiPrefix) && p[:len(apiPrefix)] == apiPrefix
		isAuthPage := len(p) >= 5 && p[:5] == "/auth"
		if isAPI || isAuthPage {
			c.Writer = &headerWriter{ResponseWriter: c.Writer, authPage: isAuthPage}
		}
		c.Next()
	}
}

type headerWriter struct {
	gin.ResponseWriter
	authPage bool
	done     bool
}

func (w *headerWriter) apply() {
	if w.done {
		return
	}
	w.done = true
	w.Header().Set("Cache-Control", "no-store")
	if w.authPage {
		w.Header().Set("Referrer-Policy", "no-referrer")
	}
}

func (w *headerWriter) WriteHeader(code int)        { w.apply(); w.ResponseWriter.WriteHeader(code) }
func (w *headerWriter) WriteHeaderNow()             { w.apply(); w.ResponseWriter.WriteHeaderNow() }
func (w *headerWriter) Write(b []byte) (int, error) { w.apply(); return w.ResponseWriter.Write(b) }
func (w *headerWriter) WriteString(s string) (int, error) {
	w.apply()
	return w.ResponseWriter.WriteString(s)
}
