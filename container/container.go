package container

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	// scaffold:example:start
	"github.com/jackc/pgx/v5/stdlib"

	examplev1 "github.com/kurnhyalcantara/probopass/gen/go/probopass/example/v1"
	// scaffold:example:end
	// scaffold:redis:start
	redislib "github.com/redis/go-redis/v9"
	// scaffold:redis:end
	grpclib "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/kurnhyalcantara/kingler/pkg/httpapi"
	"github.com/kurnhyalcantara/kingler/pkg/middleware"
	_grpc "github.com/kurnhyalcantara/kingler/pkg/platform/grpc"
	"github.com/kurnhyalcantara/kingler/pkg/platform/logger"
	"github.com/kurnhyalcantara/kingler/pkg/platform/postgres"

	// scaffold:redis:start
	"github.com/kurnhyalcantara/kingler/pkg/platform/redis"
	// scaffold:redis:end
	// scaffold:telemetry:start
	"github.com/kurnhyalcantara/kingler/pkg/platform/telemetry"
	// scaffold:telemetry:end
	// scaffold:example:start
	_validator "github.com/kurnhyalcantara/kingler/pkg/platform/validator"
	// scaffold:example:end

	"github.com/kurnhyalcantara/temtem/config"
	// scaffold:example:start
	grpcdelivery "github.com/kurnhyalcantara/temtem/internal/delivery/grpc"
	httpdelivery "github.com/kurnhyalcantara/temtem/internal/delivery/http"
	"github.com/kurnhyalcantara/temtem/internal/repository"
	"github.com/kurnhyalcantara/temtem/internal/usecase"
	"github.com/kurnhyalcantara/temtem/internal/validator"
	// scaffold:example:end
)

type Container struct {
	Config   *config.Config
	Logger   *slog.Logger
	Postgres *pgxpool.Pool
	// scaffold:redis:start
	Redis *redislib.Client
	// scaffold:redis:end
	// scaffold:telemetry:start
	Telemetry *telemetry.Telemetry
	// scaffold:telemetry:end

	// HTTPHandler serves the public REST API.
	HTTPHandler http.Handler
	// GRPCServer and HealthServer are nil when server.grpc_port is 0.
	GRPCServer   *grpclib.Server
	HealthServer *health.Server
}

func Build(ctx context.Context, cfg config.Config) (*Container, error) {
	log := logger.New(&logger.Config{
		Level:   cfg.Log.Level,
		Format:  cfg.Log.Format,
		Name:    cfg.App.Name,
		Version: cfg.App.Version,
		Env:     cfg.App.Env,
	})

	// scaffold:telemetry:start
	tel, err := telemetry.New(ctx, &telemetry.Config{
		Name:         cfg.App.Name,
		Version:      cfg.App.Version,
		Env:          cfg.App.Env,
		Enabled:      cfg.Telemetry.Enabled,
		OTLPEndpoint: cfg.Telemetry.OTLPEndpoint,
		SampleRatio:  cfg.Telemetry.SampleRatio,
	})
	if err != nil {
		return nil, fmt.Errorf("container: %w", err)
	}
	// scaffold:telemetry:end

	pg, err := postgres.New(ctx, &postgres.Config{
		DSN:             cfg.Postgres.DSN(),
		MaxConns:        cfg.Postgres.MaxConns,
		MinConns:        cfg.Postgres.MinConns,
		MaxConnLifetime: cfg.Postgres.MaxConnLifetime,
	})
	if err != nil {
		return nil, fmt.Errorf("container: %w", err)
	}

	// scaffold:redis:start
	rdb, err := redis.New(ctx, &redis.Config{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		pg.Close()
		return nil, fmt.Errorf("container: %w", err)
	}
	// scaffold:redis:end

	// scaffold:example:start
	baseValidator := _validator.New()
	val := validator.New(baseValidator)

	// Example feature: repository -> usecase -> REST and gRPC delivery.
	// scaffold:redis:start
	exampleRepo := repository.NewRedisCache(
		repository.NewPostgres(pg),
		rdb,
		cfg.Redis.CacheTTL,
		log,
	)
	// scaffold:redis:end
	// scaffold:redis:else:start
	// scaffold> exampleRepo := repository.NewPostgres(pg)
	// scaffold:redis:else:end
	exampleUsecase := usecase.New(exampleRepo)

	errCatalog, err := repository.NewErrorCatalog(stdlib.OpenDBFromPool(pg), log)
	if err != nil {
		pg.Close()
		// scaffold:redis:start
		_ = rdb.Close()
		// scaffold:redis:end
		return nil, fmt.Errorf("container: %w", err)
	}
	rend := httpdelivery.Renderer(errCatalog)
	// scaffold:example:end
	// scaffold:example:else:start
	// scaffold> rend := httpapi.Renderer{}
	// scaffold:example:else:end

	// REST: the public API, on its own port with its own caller allowlist.
	router := httpapi.NewRouter(httpapi.RouterConfig{
		Renderer: rend,
		Logger:   log,
		Callers:  httpapi.CallerConfig{Allowed: cfg.Server.RESTCallers, Logger: log},
		// scaffold:telemetry:start
		Tracing: cfg.Telemetry.Enabled,
		// scaffold:telemetry:end
	})
	// scaffold:example:start
	httpdelivery.Register(router, httpdelivery.NewHandler(exampleUsecase, val), rend)
	// scaffold:example:end

	// gRPC: service-to-service RPCs and streaming only, and only when a port
	// is configured. Interceptor chain, outermost first.
	var (
		grpcServer   *grpclib.Server
		healthServer *health.Server
	)
	if cfg.Server.GRPCPort > 0 {
		grpcServer, healthServer = _grpc.NewServer(
			middleware.RequestID(),
			middleware.Recovery(log),
			middleware.Logging(log),
			middleware.AppError(),
		)
		// scaffold:example:start
		examplev1.RegisterExampleServiceServer(grpcServer, grpcdelivery.NewHandler(exampleUsecase, val))
		// scaffold:example:end
		healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	}

	return &Container{
		Config:   &cfg,
		Logger:   log,
		Postgres: pg,
		// scaffold:redis:start
		Redis: rdb,
		// scaffold:redis:end
		// scaffold:telemetry:start
		Telemetry: tel,
		// scaffold:telemetry:end
		HTTPHandler:  router,
		GRPCServer:   grpcServer,
		HealthServer: healthServer,
	}, nil
}

// Ready reports whether downstream dependencies are reachable; it backs the
// /readyz endpoint.
func (c *Container) Ready(ctx context.Context) error {
	if err := c.Postgres.Ping(ctx); err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	// scaffold:redis:start
	if err := c.Redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	// scaffold:redis:end
	return nil
}

// Close releases resources in reverse dependency order. The servers must
// already be stopped by the caller.
func (c *Container) Close(ctx context.Context) error {
	errs := []error{
		// scaffold:redis:start
		c.Redis.Close(),
		// scaffold:redis:end
		// scaffold:telemetry:start
		c.Telemetry.Shutdown(ctx),
		// scaffold:telemetry:end
	}
	c.Postgres.Close()
	return errors.Join(errs...)
}
