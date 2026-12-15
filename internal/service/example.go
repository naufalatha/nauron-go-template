// Package service holds the business logic. It depends on small interfaces, never on
// Redis/RabbitMQ/HTTP directly, so it is unit-tested with fakes (see example_test.go).
package service

import (
	"context"

	"github.com/naufalatha/nauron/core/response"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

// Business errors: returned as-is by handlers, rendered as the response envelope.
var (
	ErrExampleNotFound = response.NotFound("example not found")
	ErrExampleExists   = response.Conflict("example already exists")
)

// ExampleRepository is what the service needs from storage (implemented by repository.Example).
type ExampleRepository interface {
	Get(ctx context.Context, id string) (*model.Example, error)
	Create(ctx context.Context, e model.Example) (created bool, err error)
}

// Publisher sends events (implemented by *rabbitx.Client).
type Publisher interface {
	Publish(ctx context.Context, exchange, routingKey string, msg any) error
}

type Example struct {
	repo ExampleRepository
	pub  Publisher
}

func NewExample(repo ExampleRepository, pub Publisher) *Example {
	return &Example{repo: repo, pub: pub}
}

func (s *Example) Get(ctx context.Context, id string) (model.Example, error) {
	e, err := s.repo.Get(ctx, id)
	if err != nil {
		return model.Example{}, err
	}
	if e == nil {
		return model.Example{}, ErrExampleNotFound
	}
	return *e, nil
}

// Create stores e and announces it on model.ExampleCreatedQueue.
// shortcut: not atomic, if Publish fails the example is saved but the event is lost; use an outbox table when events must never be lost.
func (s *Example) Create(ctx context.Context, e model.Example) error {
	created, err := s.repo.Create(ctx, e)
	if err != nil {
		return err
	}
	if !created {
		return ErrExampleExists
	}
	return s.pub.Publish(ctx, "", model.ExampleCreatedQueue, e)
}
