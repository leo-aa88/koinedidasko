// Package platform opens infrastructure from typed config.
package platform

import (
	"github.com/gombit-dev/gombit/config"
	"github.com/gombit-dev/gombit/database"
)

// OpenDatabase opens the SQL database from typed config. The schema is
// managed only by the versioned migrations in database/migrations
// (`gombit db migrate`); the server never auto-migrates.
func OpenDatabase(cfg config.DatabaseConfig) (*database.DB, error) {
	return database.Open(cfg)
}
