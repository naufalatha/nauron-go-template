// Package consumer holds RabbitMQ message handlers (the messaging edge). Like handlers,
// they decode the message and call a service; returning an error retries the message (see
// app.MQ), then moves it to <queue>.dlq.
package consumer

import (
	"context"
	"encoding/json"
	"log/slog"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

// ExampleCreated handles model.ExampleCreatedQueue.
func ExampleCreated(ctx context.Context, d amqp.Delivery) error {
	var msg model.Example
	if err := json.Unmarshal(d.Body, &msg); err != nil {
		return err
	}
	slog.InfoContext(ctx, "example created", "id", msg.ID, "name", msg.Name)
	return nil
}
