// Package repository talks to storage. It returns domain types and knows nothing about HTTP.
package repository

import (
	"context"
	"errors"

	goredis "github.com/redis/go-redis/v9"

	"github.com/naufalatha/nauron/database/redisx"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

type Example struct {
	rdb *goredis.Client
}

func NewExample(rdb *goredis.Client) *Example {
	return &Example{rdb: rdb}
}

// Get returns nil (and no error) when the example does not exist.
func (r *Example) Get(ctx context.Context, id string) (*model.Example, error) {
	name, err := r.rdb.Get(ctx, exampleKey(id)).Result()
	if errors.Is(err, redisx.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.Example{ID: id, Name: name}, nil
}

// Create stores e unless its ID is taken; created is false when it already existed.
func (r *Example) Create(ctx context.Context, e model.Example) (created bool, err error) {
	return r.rdb.SetNX(ctx, exampleKey(e.ID), e.Name, 0).Result()
}

func exampleKey(id string) string { return "example:" + id }
