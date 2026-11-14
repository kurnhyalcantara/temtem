package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5" // registers the pgx5:// driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/spf13/cobra"

	"github.com/kurnhyalcantara/temtem/config"
	"github.com/kurnhyalcantara/temtem/migrations"
)

// newMigrateCmd runs the embedded SQL migrations against the Postgres in the
// config file. golang-migrate takes a Postgres advisory lock, so concurrent
// runs (e.g. one init container per replica) are safe.
func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations (embedded in the binary)",
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "up",
			Short: "Apply all pending migrations",
			Args:  cobra.NoArgs,
			RunE: func(c *cobra.Command, _ []string) error {
				return withMigrator(c, func(m *migrate.Migrate) error {
					return ignoreNoChange(c, m.Up())
				})
			},
		},
		&cobra.Command{
			Use:   "down N",
			Short: "Roll back the last N migrations (N is required)",
			Args:  cobra.ExactArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				n, err := strconv.Atoi(args[0])
				if err != nil || n < 1 {
					return fmt.Errorf("argument N must be a positive integer, got %q", args[0])
				}
				return withMigrator(c, func(m *migrate.Migrate) error {
					return ignoreNoChange(c, m.Steps(-n))
				})
			},
		},
		&cobra.Command{
			Use:   "goto VERSION",
			Short: "Migrate up or down to a specific version",
			Args:  cobra.ExactArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				v, err := parseVersion(args[0])
				if err != nil {
					return err
				}
				return withMigrator(c, func(m *migrate.Migrate) error {
					return ignoreNoChange(c, m.Migrate(v))
				})
			},
		},
		&cobra.Command{
			Use:   "force VERSION",
			Short: "Set the version and clear the dirty flag (does not run migrations)",
			Long:  "Use only to recover from a failed migration: fix the schema by hand, then force the version it should be at.",
			Args:  cobra.ExactArgs(1),
			RunE: func(c *cobra.Command, args []string) error {
				v, err := parseVersion(args[0])
				if err != nil {
					return err
				}
				return withMigrator(c, func(m *migrate.Migrate) error { return m.Force(int(v)) })
			},
		},
		&cobra.Command{
			Use:   "version",
			Short: "Print the current migration version",
			Args:  cobra.NoArgs,
			RunE: func(c *cobra.Command, _ []string) error {
				return withMigrator(c, func(m *migrate.Migrate) error {
					v, dirty, err := m.Version()
					if errors.Is(err, migrate.ErrNilVersion) {
						_, _ = fmt.Fprintln(c.OutOrStdout(), "no migrations applied")
						return nil
					}
					if err != nil {
						return err
					}
					_, err = fmt.Fprintf(c.OutOrStdout(), "%d (dirty: %t)\n", v, dirty)
					return err
				})
			},
		},
		newMigrateCreateCmd(),
	)
	return cmd
}

func parseVersion(s string) (uint, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("argument VERSION must be a non-negative integer, got %q", s)
	}
	return uint(v), nil
}

func ignoreNoChange(c *cobra.Command, err error) error {
	if errors.Is(err, migrate.ErrNoChange) {
		_, _ = fmt.Fprintln(c.OutOrStdout(), "no change")
		return nil
	}
	return err
}

// withMigrator builds a migrator from the config file, runs fn, and closes it.
func withMigrator(c *cobra.Command, fn func(*migrate.Migrate) error) error {
	cfg, err := config.Load(config.Path)
	if err != nil {
		return err
	}
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("migrate: open embedded migrations: %w", err)
	}
	// golang-migrate's pgx v5 driver is selected by the pgx5:// scheme.
	dsn := "pgx5://" + strings.TrimPrefix(cfg.Postgres.DSN(), "postgres://")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return fmt.Errorf("migrate: connect: %w", err)
	}
	m.Log = migrateLogger{c}
	defer func() { _, _ = m.Close() }()
	return fn(m)
}

type migrateLogger struct{ c *cobra.Command }

func (l migrateLogger) Printf(format string, v ...any) {
	_, _ = fmt.Fprintf(l.c.OutOrStdout(), format, v...)
}
func (migrateLogger) Verbose() bool { return false }

// newMigrateCreateCmd scaffolds the next NNNNNN_name.{up,down}.sql pair in
// ./migrations (run from the repo root).
func newMigrateCreateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "create NAME",
		Short: "Create the next empty up/down migration pair in ./migrations",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			const dir = "migrations"
			name := strings.ToLower(strings.TrimSpace(args[0]))
			if name == "" || strings.ContainsAny(name, "/\\ ") {
				return fmt.Errorf("argument NAME must be non-empty and contain no spaces or slashes")
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				return fmt.Errorf("read %s (run from the repo root): %w", dir, err)
			}
			next := 1
			for _, e := range entries {
				prefix, _, ok := strings.Cut(e.Name(), "_")
				if !ok {
					continue
				}
				if n, err := strconv.Atoi(prefix); err == nil && n >= next {
					next = n + 1
				}
			}
			for _, dir2 := range []string{"up", "down"} {
				p := filepath.Join(dir, fmt.Sprintf("%06d_%s.%s.sql", next, name, dir2))
				if err := os.WriteFile(p, nil, 0o644); err != nil {
					return err
				}
				_, _ = fmt.Fprintln(c.OutOrStdout(), p)
			}
			return nil
		},
	}
}
