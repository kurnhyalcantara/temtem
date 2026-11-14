// Package config loads application configuration with the precedence:
// defaults < yaml file. The yaml file (config.yaml by default, see
// config.yaml.example) is the single source of truth and only needs to hold
// the keys that differ from the defaults. It is gitignored and dockerignored
// because it carries secrets; in containers it is mounted at runtime, never
// baked into the image. Environment variables are not read.
package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

// Path is the config file the CLI reads. It is relative to the working
// directory: the repo root locally, and /etc/temtem in the container image
// (its WORKDIR, where the file is mounted at runtime).
const Path = "config.yaml"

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

func defaults() map[string]any {
	return map[string]any{
		"app.name":                   "temtem",
		"app.env":                    "development",
		"app.version":                "dev",
		"server.grpc_port":           9090,
		"server.http_port":           8080,
		"server.metrics_port":        9100,
		"server.shutdown_timeout":    "15s",
		"postgres.host":              "localhost",
		"postgres.port":              5432,
		"postgres.user":              "temtem",
		"postgres.database":          "temtem",
		"postgres.ssl_mode":          "disable",
		"postgres.max_conns":         10,
		"postgres.min_conns":         2,
		"postgres.max_conn_lifetime": "1h",
		"redis.addr":                 "localhost:6379",
		"redis.db":                   0,
		"redis.cache_ttl":            "5m",
		"log.level":                  "info",
		"log.format":                 "json",
		// scaffold:telemetry:start
		"telemetry.enabled":       false,
		"telemetry.otlp_endpoint": "localhost:4317",
		"telemetry.sample_ratio":  1.0,
		// scaffold:telemetry:end
	}
}

// Load reads configuration from the defaults and, when path is non-empty, the
// yaml file at path (which overrides the defaults), then validates the result.
// An empty path means "defaults only"; a non-empty path that cannot be read is
// an error.
func Load(path string) (*Config, error) {
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaults(), "."), nil); err != nil {
		return nil, fmt.Errorf("config: load defaults: %w", err)
	}

	if path != "" {
		if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("config: load %s: %w", path, err)
		}
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("config: unmarshal: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) validate() error {
	if c.Postgres.Host == "" {
		return fmt.Errorf("config: postgres.host is required (set postgres.host in the config file)")
	}
	return nil
}
