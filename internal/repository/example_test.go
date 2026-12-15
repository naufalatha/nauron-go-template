package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/naufalatha/nauron/database/gormx"

	"github.com/naufalatha/nauron-go-template/internal/model"
	"github.com/naufalatha/nauron-go-template/internal/repository"
)

// Runs only against a migrated database: make infra migrate, then
// DATABASE_TEST_URL=postgres://postgres:postgres@localhost:5432/app?sslmode=disable go test ./...
func TestExampleIntegration(t *testing.T) {
	dsn := os.Getenv("DATABASE_TEST_URL")
	if dsn == "" {
		t.Skip("DATABASE_TEST_URL not set")
	}
	ctx := context.Background()
	db, err := gormx.New(ctx, gormx.WithDSN(dsn))
	if err != nil {
		t.Fatal(err)
	}
	defer gormx.Close(db)
	repo := repository.NewExample(db)
	id := "test-" + time.Now().Format("150405.000000")
	t.Cleanup(func() { db.Exec("DELETE FROM examples WHERE id = ?", id) })

	if e, err := repo.Get(ctx, id); err != nil || e != nil {
		t.Fatalf("missing: %v %v", e, err)
	}
	if created, err := repo.Create(ctx, model.Example{ID: id, Name: "foo"}); err != nil || !created {
		t.Fatalf("create: %v %v", created, err)
	}
	if created, err := repo.Create(ctx, model.Example{ID: id, Name: "bar"}); err != nil || created {
		t.Fatalf("duplicate must not be created: %v %v", created, err)
	}
	if e, err := repo.Get(ctx, id); err != nil || e == nil || e.Name != "foo" {
		t.Fatalf("get: %+v %v", e, err)
	}
}
