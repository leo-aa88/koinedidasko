// Command gombit is the app-owned management binary: the Gombit command tree
// (db migrate, db status, routes, config, …) run against this application.
// The production image ships it as /app/manage for the release migration.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/gombit-dev/gombit/cli"

	"github.com/leo-aa88/koinedidasko/internal/platform"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	platform.ApplyEnvAliases(true)
	root := cli.NewRoot(os.Stdout, os.Stderr)
	if err := cli.ExecuteRoot(ctx, root, os.Args[1:]); err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
