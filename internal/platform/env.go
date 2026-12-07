package platform

import (
	"bufio"
	"os"
	"strings"
)

// ApplyEnvAliases maps the deployment-facing variable names of the technical
// design (APP_ENV, PORT, DATABASE_URL, MIGRATION_DATABASE_URL, LOG_LEVEL) onto
// the GOMBIT_* variables the framework's typed config reads. An explicitly
// set GOMBIT_* variable always wins. It must run before config.Load.
//
// The framework applies a local `.env` only inside config.Load, so the alias
// names are also looked up in `.env` here (the process environment wins).
//
// forMigration is true in the management binary: it then prefers
// MIGRATION_DATABASE_URL (a direct, unpooled connection) when one is set.
// The server always uses DATABASE_URL.
func ApplyEnvAliases(forMigration bool) {
	file := readDotEnv(".env")
	get := func(name string) string {
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
		return file[name]
	}
	alias := func(target, value string) {
		if value != "" && get(target) == "" {
			_ = os.Setenv(target, value)
		}
	}
	alias("GOMBIT_ENV", get("APP_ENV"))
	if port := get("PORT"); port != "" {
		alias("GOMBIT_HTTP_ADDR", ":"+port)
	}
	dsn := get("DATABASE_URL")
	if m := get("MIGRATION_DATABASE_URL"); m != "" && forMigration {
		dsn = m
	}
	if dsn != "" {
		alias("GOMBIT_DATABASE_DRIVER", "postgres")
		alias("GOMBIT_DATABASE_DSN", dsn)
	}
	alias("GOMBIT_LOG_LEVEL", get("LOG_LEVEL"))
}

// readDotEnv parses KEY=VALUE lines; one layer of matching quotes is removed
// and an unquoted trailing "# comment" is dropped. A missing file is fine.
func readDotEnv(path string) map[string]string {
	out := map[string]string{}
	fh, err := os.Open(path)
	if err != nil {
		return out
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key, val = strings.TrimSpace(key), strings.TrimSpace(val)
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') {
			if end := strings.IndexByte(val[1:], val[0]); end >= 0 {
				val = val[1 : end+1]
			}
		} else if i := strings.Index(val, " #"); i >= 0 {
			val = strings.TrimSpace(val[:i])
		}
		out[key] = val
	}
	return out
}
