// Command api serves HTTP. Wiring is plain constructor calls: repository -> service -> handler.
package main

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v3"

	"github.com/naufalatha/nauron/core/config"
	"github.com/naufalatha/nauron/core/health"
	"github.com/naufalatha/nauron/database/gormx"
	"github.com/naufalatha/nauron/http/fiberx"

	"github.com/naufalatha/nauron-go-template/internal/app"
	"github.com/naufalatha/nauron-go-template/internal/handler"
	"github.com/naufalatha/nauron-go-template/internal/repository"
	"github.com/naufalatha/nauron-go-template/internal/service"
)

func main() { app.Main(run) }

func run(ctx context.Context, fail context.CancelCauseFunc) error {
	// --- infra (delete what this service doesn't use) ---
	db, err := app.Postgres(ctx)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	bus, err := app.MQ(fail)
	if err != nil {
		return err
	}

	// --- layers ---
	example := handler.NewExample(service.NewExample(repository.NewExample(db), bus))

	// --- routes ---
	// GET /ready: 503 while Postgres is unreachable and from the moment shutdown starts
	probe := health.New(ctx, map[string]health.Check{"postgres": sqlDB.PingContext})
	srv := fiberx.New(fiberx.WithName(app.Name()), fiberx.WithLogger(slog.Default()), fiberx.WithReadiness(probe))
	v1 := srv.Group("/api/v1") // Group(prefix, decorators...), e.g. middleware.AuthUser()
	v1.Handle(fiber.MethodGet, "/examples/:id", example.Get)
	v1.Handle(fiber.MethodPost, "/examples", example.Create)

	return srv.Run(ctx, ":"+config.String("PORT", "8080"), bus.Close, func() error { return gormx.Close(db) })
}
