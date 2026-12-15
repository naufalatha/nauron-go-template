// Package repository talks to storage. It returns domain types and knows nothing about HTTP.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/naufalatha/nauron-go-template/internal/model"
)

type Example struct {
	db *gorm.DB
}

func NewExample(db *gorm.DB) *Example {
	return &Example{db: db}
}

// Get returns nil (and no error) when the example does not exist.
func (r *Example) Get(ctx context.Context, id string) (*model.Example, error) {
	var e model.Example
	err := r.db.WithContext(ctx).Table("examples").Where("id = ?", id).Take(&e).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// Create stores e unless its ID is taken; created is false when it already existed.
func (r *Example) Create(ctx context.Context, e model.Example) (created bool, err error) {
	res := r.db.WithContext(ctx).Table("examples").Clauses(clause.OnConflict{DoNothing: true}).Create(&e)
	return res.RowsAffected == 1, res.Error
}
