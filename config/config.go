// Package config loads application configuration from a single yaml file (see
// config.yaml.example). The file is the single source of truth: there are no
// built-in defaults, and keys are not validated, so a missing key decodes to
// its zero value. It is gitignored and dockerignored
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

type (
	Config struct {
		App      App      `koanf:"app"`
		Server   Server   `koanf:"server"`
		Postgres Postgres `koanf:"postgres"`
		Redis    Redis    `koanf:"redis"`
		Log      Log      `koanf:"log"`
		// scaffold:telemetry:start
		Telemetry Telemetry `koanf:"telemetry"`
		// scaffold:telemetry:end
	}

	App struct {
		Name    string `koanf:"name"`
		Env     string `koanf:"env"` // development | staging | production
		Version string `koanf:"version"`
	}

	Server struct {
		// GRPCPort serves service-to-service RPCs and streaming. 0 disables
		// the gRPC server: it runs only once such an RPC has shipped.
		GRPCPort int `koanf:"grpc_port"`
		// HTTPPort serves the public REST API.
		HTTPPort int `koanf:"http_port"`
		// RESTCallers are the SPIFFE IDs allowed on the REST port (BFF, API
		// Gateway, internal API Gateway), read from X-Forwarded-Client-Cert.
		// Every other caller gets HTTP 403 ERR-ACCESS-001. Empty disables the
		// check: only for local development without a mesh.
		RESTCallers     []string      `koanf:"rest_callers"`
		MetricsPort     int           `koanf:"metrics_port"`
		ShutdownTimeout time.Duration `koanf:"shutdown_timeout"`
	}

	Postgres struct {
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

	Redis struct {
		Addr     string        `koanf:"addr"`
		Password string        `koanf:"password"`
		DB       int           `koanf:"db"`
		CacheTTL time.Duration `koanf:"cache_ttl"`
	}

	Log struct {
		Level  string `koanf:"level"`  // debug | info | warn | error
		Format string `koanf:"format"` // json | text
	}

	// scaffold:telemetry:start
	Telemetry struct {
		Enabled      bool    `koanf:"enabled"`
		OTLPEndpoint string  `koanf:"otlp_endpoint"`
		SampleRatio  float64 `koanf:"sample_ratio"`
	}
	// scaffold:telemetry:end
)

func (a App) IsProduction() bool { return a.Env == "production" }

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

func Load(path string) (cfg Config, err error) {
	k := koanf.New(".")

	if errLoad := k.Load(file.Provider(path), yaml.Parser()); errLoad != nil {
		err = fmt.Errorf("config: load %s: %w", path, errLoad)
		return
	}

	if errUnmarshal := k.Unmarshal("", &cfg); errUnmarshal != nil {
		err = fmt.Errorf("config: unmarshal: %w", errUnmarshal)
		return
	}

	if errValidate := cfg.validate(); errValidate != nil {
		err = fmt.Errorf("config: validate: %w", errValidate)
		return
	}

	return cfg, nil
}

func (c Config) validate() error {
	var errs []error
	require := func(ok bool, key string) {
		if !ok {
			errs = append(errs, fmt.Errorf("%s is required", key))
		}
	}

	require(c.App.Name != "", "app.name")
	require(c.App.Env != "", "app.env")

	require(c.Server.GRPCPort >= 0, "server.grpc_port")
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

	require(c.Log.Level != "", "log.level")
	require(c.Log.Format != "", "log.format")

	return errors.Join(errs...)
}
