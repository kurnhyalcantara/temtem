// Package config loads application configuration from a single yaml file (see
// config.yaml.example). The file is the single source of truth: there are no
// built-in defaults, so every required key must be set (validation reports the
// missing ones). It is gitignored and dockerignored
// because it carries secrets; in containers it is mounted at runtime, never
// baked into the image. Environment variables are not read.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	App      App      `koanf:"app"`
	Server   Server   `koanf:"server"`
	Postgres Postgres `koanf:"postgres"`
	Redis    Redis    `koanf:"redis"`
	Log      Log      `koanf:"log"`
	// scaffold:telemetry:start
	Telemetry Telemetry `koanf:"telemetry"`
	// scaffold:telemetry:end
}

type App struct {
	Name    string `koanf:"name"`
	Env     string `koanf:"env"` // development | staging | production
	Version string `koanf:"version"`
}

func (a App) IsProduction() bool { return a.Env == "production" }

type Server struct {
	GRPCPort        int           `koanf:"grpc_port"`
	HTTPPort        int           `koanf:"http_port"`
	MetricsPort     int           `koanf:"metrics_port"`
	ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
}

type Postgres struct {
	Host            string        `koanf:"host"`
	Port            int           `koanf:"port"`
	User            string        `koanf:"user"`
	Password        string        `koanf:"password"`
	Database        string        `koanf:"database"`
	SSLMode         string        `koanf:"ssl_mode"`
	MaxConns        int32         `koanf:"max_conns"`
	MinConns        int32         `koanf:"min_conns"`
	MaxConnLifetime time.Duration `koanf:"max_conn_lifetime"`
}

// DSN returns the connection URL. User and password are percent-encoded, so
// reserved characters (e.g. '@') are safe.
func (p Postgres) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		Path:     "/" + p.Database,
		RawQuery: url.Values{"sslmode": {p.SSLMode}}.Encode(),
	}
	return u.String()
}

type Redis struct {
	Addr     string `koanf:"addr"`
	Password string `koanf:"password"`
	DB       int    `koanf:"db"`
	// CacheTTL bounds how long the read-through cache decorator keeps entries.
	CacheTTL time.Duration `koanf:"cache_ttl"`
}

type Log struct {
	Level  string `koanf:"level"`  // debug | info | warn | error
	Format string `koanf:"format"` // json | text
}

// scaffold:telemetry:start
type Telemetry struct {
	Enabled      bool    `koanf:"enabled"`
	OTLPEndpoint string  `koanf:"otlp_endpoint"`
	SampleRatio  float64 `koanf:"sample_ratio"`
}

// scaffold:telemetry:end

// Load reads the yaml file at path, decodes it into Config, and validates it.
// There are no built-in defaults: every required key must be present in the
// file (see config.yaml.example), and a missing or unreadable file is an error.
func Load(path string) (*Config, error) {
	k := koanf.New(".")

	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("config: load %s: %w", path, err)
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("config: unmarshal: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	return &cfg, nil
}

// validate rejects missing keys, which would otherwise decode to zero values
// (a 0 port, a 0s timeout) and fail in confusing ways later. All problems are
// reported together.
func (c *Config) validate() error {
	var errs []error
	require := func(ok bool, key string) {
		if !ok {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
	}

	require(c.App.Name != "", "app.name")
	require(c.App.Env != "", "app.env")

	require(c.Server.GRPCPort > 0, "server.grpc_port")
	require(c.Server.HTTPPort > 0, "server.http_port")
	require(c.Server.MetricsPort > 0, "server.metrics_port")
	require(c.Server.ShutdownTimeout > 0, "server.shutdown_timeout")

	require(c.Postgres.Host != "", "postgres.host")
	require(c.Postgres.Port > 0, "postgres.port")
	require(c.Postgres.User != "", "postgres.user")
	require(c.Postgres.Password != "", "postgres.password")
	require(c.Postgres.Database != "", "postgres.database")
	require(c.Postgres.SSLMode != "", "postgres.ssl_mode")
	require(c.Postgres.MaxConns > 0, "postgres.max_conns")
	require(c.Postgres.MaxConnLifetime > 0, "postgres.max_conn_lifetime")

	require(c.Redis.Addr != "", "redis.addr")
	require(c.Redis.CacheTTL > 0, "redis.cache_ttl")

	require(c.Log.Level != "", "log.level")
	require(c.Log.Format != "", "log.format")

	// scaffold:telemetry:start
	if c.Telemetry.Enabled {
		require(c.Telemetry.OTLPEndpoint != "", "telemetry.otlp_endpoint")
		require(c.Telemetry.SampleRatio > 0, "telemetry.sample_ratio")
	}
	// scaffold:telemetry:end

	return errors.Join(errs...)
}
