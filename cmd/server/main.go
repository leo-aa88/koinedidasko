// Command server is the single application process: API, embedded frontend
// and embedded curriculum bundle. It is stateless apart from PostgreSQL.
package main

import (
	"context"
	"fmt"
	"log"
	_ "time/tzdata" // IANA zones for streak dates, independent of the image

	"github.com/gombit-dev/gombit/config"
	"github.com/gombit-dev/gombit/framework"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/app"
	"github.com/leo-aa88/koinedidasko/internal/appconfig"
	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/platform"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	platform.ApplyEnvAliases(false)
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	appCfg, err := appconfig.Load(cfg.Environment == config.EnvironmentProduction, cfg.Auth.CookieSecure)
	if err != nil {
		return err
	}
	// Content is embedded and verified against its manifest before anything
	// else starts; a tampered or unreviewed bundle never serves a request.
	bundle, err := content.Load(contentfs.Bundle())
	if err != nil {
		return fmt.Errorf("content bundle: %w", err)
	}
	if err := app.CheckContent(bundle, appCfg); err != nil {
		return err
	}
	db, err := platform.OpenDatabase(cfg.Database)
	if err != nil {
		return err
	}
	a, err := app.Build(cfg, appCfg, db, bundle, nil)
	if err != nil {
		_ = db.Close()
		return err
	}
	a.Framework.OnStop(func(context.Context) error { return db.Close() })
	return framework.Run(a.Framework)
}
