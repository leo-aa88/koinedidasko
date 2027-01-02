// Package app wires the application: framework, middleware, domain services
// and routes. cmd/server and the integration tests build the same app.
package app

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"
	gauth "github.com/gombit-dev/gombit/auth"
	"github.com/gombit-dev/gombit/config"
	"github.com/gombit-dev/gombit/database"
	"github.com/gombit-dev/gombit/framework"
	"go.uber.org/zap"

	"github.com/leo-aa88/koinedidasko/internal/api"
	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/authn"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/exercise"
	"github.com/leo-aa88/koinedidasko/internal/learning"
	"github.com/leo-aa88/koinedidasko/internal/seo"
	"github.com/leo-aa88/koinedidasko/internal/web"
)

// App is the wired application.
type App struct {
	Framework *framework.App
	API       *api.API
	Auth      *authn.Service
	Learn     *learning.Service
	Clock     *api.Clock
	DevMail   *authn.DevMailer
}

// CheckContent applies the production content gate: a bundle that has not
// passed editorial review is refused unless this is an explicit staging run.
func CheckContent(b *content.Bundle, cfg appconfig.Config) error {
	if cfg.ExpectedContentHash != "" && cfg.ExpectedContentHash != b.Manifest.Hash {
		return fmt.Errorf("content bundle hash %s does not match CONTENT_EXPECTED_HASH", b.Manifest.Hash)
	}
	if cfg.Production && b.Manifest.ReleaseStatus != "released" && !cfg.Staging {
		return fmt.Errorf("content %s is %q, not released: it has not passed editorial review and cannot be served in production (see docs/RELEASE_CHECKLIST.md)",
			b.Manifest.ContentVersion, b.Manifest.ReleaseStatus)
	}
	if len(b.Lessons()) == 0 {
		return fmt.Errorf("content bundle has no lessons")
	}
	return nil
}

// Build wires the application. mailer may be nil to select it from appCfg.
func Build(cfg config.Config, appCfg appconfig.Config, db *database.DB, bundle *content.Bundle, mailer authn.Mailer) (*App, error) {
	if err := CheckContent(bundle, appCfg); err != nil {
		return nil, err
	}
	if !appCfg.ShowDrafts {
		bundle = bundle.WithoutDrafts()
	}
	// The framework's password/JWT auth is not used (docs/adr/0002): with no
	// JWT secret it mounts no auth routes. Its CSRF middleware is reused below,
	// keyed with the application secret.
	csrfCfg := cfg
	csrfCfg.Auth.JWTSecret = appCfg.Secret
	cfg.Auth.JWTSecret = ""
	fw, err := framework.New(
		framework.WithConfig(cfg),
		framework.WithDatabase(db),
		framework.WithEmbeddedFrontend(web.FS()),
		framework.WithShutdownDrainDelay(drainDelay(appCfg.Production)),
	)
	if err != nil {
		return nil, err
	}
	logger := fw.Logger()
	clock := &api.Clock{}
	out := &App{Framework: fw, Clock: clock}

	authCfg := authn.DefaultConfig()
	authCfg.Origin, authCfg.Secret, authCfg.SecureCookies = appCfg.Origin, []byte(appCfg.Secret), appCfg.SecureCookies
	authCfg.EmailLimit, authCfg.IPLimit = appCfg.EmailLimit, appCfg.IPLimit
	switch {
	case mailer != nil:
		if dm, ok := mailer.(*authn.DevMailer); ok {
			out.DevMail = dm
		}
	case appCfg.MailDriver == "dev":
		out.DevMail = authn.NewDevMailer()
		mailer = out.DevMail
		logger.Warn("mail: using the local fake mail sink; sign-in links are shown in the app, no email is sent")
	default:
		mailer = &authn.ResendMailer{APIKey: appCfg.ResendAPIKey, From: appCfg.MailFrom, LinkTTL: authCfg.LinkTTL}
	}
	out.Auth = authn.New(fw.DB(), authCfg, mailer, clock.Now, logger)
	out.Learn = &learning.Service{DB: fw.DB(), B: bundle, Eng: &exercise.Engine{B: bundle}, Now: clock.Now, Limit: out.Auth.Allow, Seed: randomSeed}

	// Global middleware for everything registered from here on: privacy
	// headers, what search engines may index, a strict Origin check, and the
	// framework's signed double-submit CSRF token on every state-changing
	// request.
	site := seo.New(seo.Config{Origin: appCfg.Origin, ExtraOrigins: appCfg.ExtraOrigins, APIPrefix: cfg.API.Prefix, Production: appCfg.Production})
	router := fw.Router()
	router.Use(api.PrivacyHeaders(cfg.API.Prefix), site.Middleware(), api.OriginGuard(appCfg.AllowedOrigins(cfg.HTTP.Addr)), gauth.CSRFMiddleware(csrfCfg))
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"data": gin.H{"status": "ok"}}) })
	site.Register(router)

	out.API = &api.API{Cfg: appCfg, Auth: out.Auth, Learn: out.Learn, Bundle: bundle, Clock: clock, Log: logger, DevMail: out.DevMail, Prefix: cfg.API.Prefix, HTTPAddr: cfg.HTTP.Addr}
	humaAPI := fw.API()
	humaAPI.UseMiddleware(out.API.WithClientIP())
	if oapi := humaAPI.OpenAPI(); oapi != nil {
		oapi.Info.Title, oapi.Info.Version = "Koine Didasko API", "1"
		if oapi.Components.SecuritySchemes == nil {
			oapi.Components.SecuritySchemes = map[string]*huma.SecurityScheme{}
		}
		oapi.Components.SecuritySchemes["session"] = &huma.SecurityScheme{Type: "apiKey", In: "cookie", Name: out.API.CookieName()}
	}
	out.API.Register(humaAPI)

	stop := make(chan struct{})
	fw.OnStart(func(ctx context.Context) error {
		logger.Info("content loaded", zap.String("version", bundle.Manifest.ContentVersion), zap.String("status", bundle.Manifest.ReleaseStatus),
			zap.String("hash", bundle.Manifest.Hash[:12]), zap.Int("lessons", len(bundle.Lessons())), zap.Bool("drafts", appCfg.ShowDrafts), zap.Int("forms", len(bundle.Forms)))
		go func() {
			t := time.NewTicker(30 * time.Minute)
			defer t.Stop()
			for {
				sctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				if err := out.Auth.Sweep(sctx); err != nil {
					logger.Warn("auth: sweep failed", zap.Error(err))
				}
				cancel()
				select {
				case <-t.C:
				case <-stop:
					return
				}
			}
		}()
		return nil
	})
	fw.OnStop(func(context.Context) error {
		close(stop)
		return nil
	})
	return out, nil
}

func drainDelay(production bool) time.Duration {
	if production {
		return 5 * time.Second
	}
	return 0
}

func randomSeed() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return time.Now().UnixNano()
	}
	return int64(binary.LittleEndian.Uint64(b[:]) >> 1)
}
