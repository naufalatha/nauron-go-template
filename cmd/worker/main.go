// Command worker runs the RabbitMQ consumers. It scales independently of the api.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/naufalatha/nauron/core/config"
	"github.com/naufalatha/nauron/core/health"
	"github.com/naufalatha/nauron/messaging/rabbitx"

	"github.com/naufalatha/nauron-go-template/internal/app"
	"github.com/naufalatha/nauron-go-template/internal/consumer"
	"github.com/naufalatha/nauron-go-template/internal/model"
)

func main() { app.Main(run) }

func run(ctx context.Context, fail context.CancelCauseFunc) error {
	bus, err := app.MQ(fail)
	if err != nil {
		return err
	}

	// queue -> handler. Handlers that need a service get it wired here, like cmd/api does.
	consumers := map[string]rabbitx.Handler{
		model.ExampleCreatedQueue: consumer.ExampleCreated,
	}
	prefetch := config.Int("CONSUMER_PREFETCH", 10)
	// each consumer handles one message at a time, so N consumers per queue process N in
	// parallel. Messages of one queue are then no longer handled in order.
	workers := max(config.Int("CONSUMER_WORKERS", 4), 1)

	var wg sync.WaitGroup
	for queue, h := range consumers {
		for range workers {
			wg.Go(func() {
				// a dead consumer (e.g. connection lost) stops the whole worker so it gets restarted
				if err := bus.Consume(ctx, queue, prefetch, h); err != nil {
					fail(err)
				}
			})
		}
	}
	slog.Info("worker started", "queues", len(consumers), "workers_per_queue", workers)

	// GET /health and /ready for the orchestrator; /ready fails once shutdown starts
	probes := &http.Server{Addr: ":" + config.String("PROBE_PORT", "8081"), Handler: health.New(ctx, nil), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := probes.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			fail(err)
		}
	}()

	wg.Wait() // on shutdown each Consume finishes its in-flight message, then returns
	_ = probes.Close()
	return bus.Close()
}
