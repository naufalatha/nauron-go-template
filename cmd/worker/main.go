// Command worker runs the RabbitMQ consumers. It scales independently of the api.
package main

import (
	"context"
	"log/slog"
	"sync"

	"github.com/naufalatha/nauron/core/config"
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

	var wg sync.WaitGroup
	for queue, h := range consumers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// a dead consumer (e.g. connection lost) stops the whole worker so it gets restarted
			if err := bus.Consume(ctx, queue, prefetch, h); err != nil {
				fail(err)
			}
		}()
	}
	slog.Info("worker started", "consumers", len(consumers))

	wg.Wait() // on shutdown each Consume finishes its in-flight message, then returns
	return bus.Close()
}
