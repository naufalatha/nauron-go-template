package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/naufalatha/nauron-go-template/internal/model"
	"github.com/naufalatha/nauron-go-template/internal/service"
)

// Fakes stand in for Redis/RabbitMQ: this is why the service depends on interfaces.
type fakeRepo map[string]string

func (f fakeRepo) Get(_ context.Context, id string) (*model.Example, error) {
	name, ok := f[id]
	if !ok {
		return nil, nil
	}
	return &model.Example{ID: id, Name: name}, nil
}

func (f fakeRepo) Create(_ context.Context, e model.Example) (bool, error) {
	if _, ok := f[e.ID]; ok {
		return false, nil
	}
	f[e.ID] = e.Name
	return true, nil
}

type fakePub struct{ keys []string }

func (f *fakePub) Publish(_ context.Context, _, routingKey string, _ any) error {
	f.keys = append(f.keys, routingKey)
	return nil
}

func TestExample(t *testing.T) {
	ctx := context.Background()
	pub := &fakePub{}
	svc := service.NewExample(fakeRepo{}, pub)

	if _, err := svc.Get(ctx, "1"); !errors.Is(err, service.ErrExampleNotFound) {
		t.Fatalf("get missing: got %v, want ErrExampleNotFound", err)
	}

	if err := svc.Create(ctx, model.Example{ID: "1", Name: "foo"}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(pub.keys) != 1 || pub.keys[0] != model.ExampleCreatedQueue {
		t.Fatalf("create must publish once to %s, got %v", model.ExampleCreatedQueue, pub.keys)
	}

	if got, err := svc.Get(ctx, "1"); err != nil || got.Name != "foo" {
		t.Fatalf("get: got %+v, %v", got, err)
	}

	if err := svc.Create(ctx, model.Example{ID: "1", Name: "bar"}); !errors.Is(err, service.ErrExampleExists) {
		t.Fatalf("duplicate: got %v, want ErrExampleExists", err)
	}
	if len(pub.keys) != 1 {
		t.Fatal("a rejected create must not publish")
	}
}
