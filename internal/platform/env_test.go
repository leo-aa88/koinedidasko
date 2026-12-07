package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnvAliases(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	for _, k := range []string{"APP_ENV", "PORT", "DATABASE_URL", "MIGRATION_DATABASE_URL", "LOG_LEVEL", "GOMBIT_ENV", "GOMBIT_HTTP_ADDR", "GOMBIT_DATABASE_DSN", "GOMBIT_DATABASE_DRIVER", "GOMBIT_LOG_LEVEL"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	env := "# local\nAPP_ENV=development   # comment\nPORT=9090\nDATABASE_URL=\"postgres://u:p@h/db?sslmode=disable&x=1\"\nMIGRATION_DATABASE_URL='postgres://direct/db'\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	ApplyEnvAliases(false)
	if os.Getenv("GOMBIT_ENV") != "development" || os.Getenv("GOMBIT_HTTP_ADDR") != ":9090" || os.Getenv("GOMBIT_DATABASE_DRIVER") != "postgres" ||
		os.Getenv("GOMBIT_DATABASE_DSN") != "postgres://u:p@h/db?sslmode=disable&x=1" {
		t.Fatalf("server aliases: env=%q addr=%q dsn=%q", os.Getenv("GOMBIT_ENV"), os.Getenv("GOMBIT_HTTP_ADDR"), os.Getenv("GOMBIT_DATABASE_DSN"))
	}
	os.Unsetenv("GOMBIT_DATABASE_DSN")
	ApplyEnvAliases(true)
	if os.Getenv("GOMBIT_DATABASE_DSN") != "postgres://direct/db" {
		t.Fatalf("the management binary should prefer the direct migration URL: %q", os.Getenv("GOMBIT_DATABASE_DSN"))
	}
	// The process environment beats .env, and an explicit GOMBIT_* beats an alias.
	os.Unsetenv("GOMBIT_DATABASE_DSN")
	t.Setenv("DATABASE_URL", "postgres://from-env/db")
	t.Setenv("GOMBIT_HTTP_ADDR", ":1234")
	ApplyEnvAliases(false)
	if os.Getenv("GOMBIT_DATABASE_DSN") != "postgres://from-env/db" || os.Getenv("GOMBIT_HTTP_ADDR") != ":1234" {
		t.Fatalf("precedence: dsn=%q addr=%q", os.Getenv("GOMBIT_DATABASE_DSN"), os.Getenv("GOMBIT_HTTP_ADDR"))
	}
}
