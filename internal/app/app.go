// Package app is the wiring shared by cmd/api and cmd/worker: service name, process
// lifecycle and infra clients. Each cmd builds its own layers on top (manual DI, no container).
package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path"
	"runtime/debug"
	"syscall"
	"time"

	"gorm.io/gorm"

	"github.com/naufalatha/nauron/core/config"
	"github.com/naufalatha/nauron/core/logger"
	"github.com/naufalatha/nauron/core/tracer/otel"
	"github.com/naufalatha/nauron/database/gormx"
	"github.com/naufalatha/nauron/messaging/rabbitx"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

// Name is the last element of the module path (github.com/x/order-service -> order-service),
// so services created with gonew are named correctly without editing anything.
func Name() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Path != "" {
		return path.Base(bi.Main.Path)
	}
	return "service"
}

// Main sets up the JSON logger (slog default) and tracing (when OTEL_ENDPOINT is set), and runs fn with a ctx that is cancelled on
// SIGINT/SIGTERM, or with a cause when background work calls fail(err). Any error exits
// non-zero so the orchestrator restarts the process.
func Main(fn func(ctx context.Context, fail context.CancelCauseFunc) error) {
	log := logger.New(Name(), config.String("LOG_LEVEL", "info"))
	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	ctx, fail := context.WithCancelCause(sigCtx)

	// every nauron adapter takes its spans from the global provider installed here; for a span
	// of your own: go.opentelemetry.io/otel.Tracer(app.Name()).Start(ctx, "Thing.Do")
	_, shutdownTracer, err := otel.NewTracer(ctx,
		otel.WithServiceName(Name()),
		otel.WithEndpoint(config.String("OTEL_ENDPOINT", "")), // empty = no export
		otel.WithInsecure(config.Bool("OTEL_INSECURE", true)),
	)
	if err == nil {
		err = fn(ctx, fail)
		flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if ferr := shutdownTracer(flushCtx); ferr != nil {
			log.Warn("tracer flush failed", "err", ferr) // lost spans must not fail the service
		}
		cancel()
	}
	if cause := context.Cause(ctx); cause != nil && !errors.Is(cause, context.Canceled) {
		err = errors.Join(cause, err)
	}
	fail(nil)
	stop()
	if err != nil {
		log.Error("service stopped", "err", err)
		os.Exit(1)
	}
}

// Postgres connects to DATABASE_URL (required, so a missing config fails at boot). The schema
// comes from migrations/ (make migrate), never from the service itself.
func Postgres(ctx context.Context) (*gorm.DB, error) {
	return gormx.New(ctx,
		gormx.WithDSN(config.Must("DATABASE_URL")),
		gormx.WithConnectionPool(config.Int("DB_MAX_IDLE", 10), config.Int("DB_MAX_OPEN", 25), 30*time.Minute),
	)
}

// MQ connects to RABBITMQ_URL, declares this service's queues (both binaries do, so a publish
// never goes to a missing queue) and calls fail when the publish channel dies, because every
// Publish would fail from then on.
func MQ(fail context.CancelCauseFunc) (*rabbitx.Client, error) {
	bus, err := rabbitx.New(
		rabbitx.WithURL(config.Must("RABBITMQ_URL")),
		// a failed message is retried 3 times, 10s apart, then moved to <queue>.dlq
		rabbitx.WithQueues(rabbitx.Queue{Name: model.ExampleCreatedQueue, MaxRetries: 3, RetryDelay: 10 * time.Second}),
	)
	if err != nil {
		return nil, err
	}
	go func() {
		if err := <-bus.Closed(); err != nil {
			fail(fmt.Errorf("rabbitmq publish channel: %w", err))
		}
	}()
	return bus, nil
}
