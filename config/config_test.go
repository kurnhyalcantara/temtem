package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadYAMLOverridesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("postgres:\n  host: db\n  password: \"p@ss/w:rd\"\nserver:\n  grpc_port: 1234\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEMTEM_POSTGRES__HOST", "ignored") // env is not read

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.Host != "db" || cfg.Server.GRPCPort != 1234 {
		t.Fatalf("yaml not applied: %+v", cfg)
	}
	if cfg.Server.HTTPPort != 8080 {
		t.Fatalf("default lost: %d", cfg.Server.HTTPPort)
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

func TestLoadEmptyPathUsesDefaults(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Postgres.Host != "localhost" {
		t.Fatalf("host = %q", cfg.Postgres.Host)
	}
}
