.PHONY: run-api run-worker test build infra infra-down docker rename

NAME := $(notdir $(shell awk '/^module /{print $$2}' go.mod))

# load .env (copied from .env.example on first run), then run the HTTP api / the consumers
run-api run-worker: run-%:
	@[ -f .env ] || cp .env.example .env
	set -a; . ./.env; set +a; go run ./cmd/$*

test:
	go test ./...

build:
	CGO_ENABLED=0 go build -o bin/ ./cmd/...  # bin/api, bin/worker

# local Redis + RabbitMQ (management UI: http://localhost:15672 guest/guest)
infra:
	docker compose up -d

infra-down:
	docker compose down

docker:
	docker build -t $(NAME) .

# make rename MODULE=github.com/acme/order-service: your module path, imports and README title
rename:
	@scripts/rename.sh $(MODULE)
