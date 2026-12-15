.PHONY: run-api run-worker test build infra infra-down migrate migrate-down docker rename

NAME := $(notdir $(shell awk '/^module /{print $$2}' go.mod))

GOOSE := go run github.com/pressly/goose/v3/cmd/goose@v3.30.2

# load .env (copied from .env.example on first run), then run the HTTP api / the consumers
run-api run-worker: run-%: .env
	set -a; . ./.env; set +a; go run ./cmd/$*

.env:
	cp .env.example .env

test:
	go test ./...

build:
	CGO_ENABLED=0 go build -o bin/ ./cmd/...  # bin/api, bin/worker

# apply / roll back one step of migrations/ on DATABASE_URL (from .env)
migrate: .env
	set -a; . ./.env; set +a; $(GOOSE) -dir migrations postgres "$$DATABASE_URL" up

migrate-down: .env
	set -a; . ./.env; set +a; $(GOOSE) -dir migrations postgres "$$DATABASE_URL" down

# local Postgres + RabbitMQ (management UI: http://localhost:15672 guest/guest)
infra:
	docker compose up -d

infra-down:
	docker compose down

docker:
	docker build -t $(NAME) .

# make rename MODULE=github.com/acme/order-service: your module path, imports and README title
rename:
	@scripts/rename.sh $(MODULE)
