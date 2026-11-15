package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validYAML = `
app: {name: temtem, env: development}
server: {grpc_port: 1234, http_port: 8080, metrics_port: 9100, shutdown_timeout: 15s}
postgres:
  host: db
  port: 5432
  user: temtem
  password: "p@ss/w:rd"
  database: temtem
  ssl_mode: disable
  max_conns: 10
  max_conn_lifetime: 1h
redis: {addr: "localhost:6379", cache_ttl: 5m}
log: {level: info, format: json}
`

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	t.Setenv("TEMTEM_POSTGRES__HOST", "ignored") // env is not read

	cfg, err := Load(writeConfig(t, validYAML))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.Host != "db" || cfg.Server.GRPCPort != 1234 {
		t.Fatalf("yaml not applied: %+v", cfg)
	}
	want := "postgres://temtem:p%40ss%2Fw%3Ard@db:5432/temtem?sslmode=disable"
	if got := cfg.Postgres.DSN(); got != want {
		t.Fatalf("DSN = %q, want %q", got, want)
	}
}

func TestLoadMissingFileErrors(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadReportsAllMissingKeys(t *testing.T) {
	_, err := Load(writeConfig(t, "app: {name: temtem}\n"))
	if err == nil {
		t.Fatal("expected validation error")
	}
	for _, key := range []string{"app.env", "server.grpc_port", "postgres.host", "postgres.password", "log.level"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("error should mention %s: %v", key, err)
		}
	}
}
