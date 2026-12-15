# nauron-go-template

Starter for a new Go microservice built on [nauron](https://github.com/naufalatha/nauron). It ships a working example feature end to end: an HTTP API that stores data in Redis and publishes an event to RabbitMQ, and a worker that consumes it.

## Features

- **Two processes, one image:**
  - `api` serves HTTP.
  - `worker` runs the RabbitMQ consumers.

  Each scales and restarts on its own.
- **Layered architecture:** handler / consumer → service → repository, with dependencies pointing inward. Business logic is unit-tested with fakes, no Docker needed.
- **HTTP via nauron:**
  - JSON response envelope with typed errors
  - request validation
  - request ID
  - access log
  - panic recovery
  - `/health`
- **RabbitMQ consumer** with retries: a failed message is retried 3 times, 10s apart, then moved to `<queue>.dlq`.
- **JSON logs** with `request_id`, `trace_id` and `span_id`.
- **OpenTelemetry tracing**, turned on by setting `OTEL_ENDPOINT`: spans for HTTP requests, Redis commands and RabbitMQ messages, and a trace continues from the API that publishes to the worker that consumes.
- **Graceful shutdown** on SIGINT/SIGTERM. If a background dependency dies (for example the RabbitMQ connection), the process exits non-zero so the orchestrator restarts it.
- **Config from environment variables.** Required values fail at startup, not at the first request.
- **Distroless Docker image** and **GitHub Actions CI** (gofmt, vet, race tests, docker build).

## Requirements

- Go 1.26+
- Docker, for local Redis and RabbitMQ and for building the image

## Create a new service

On GitHub, click **Use this template** to create your repository, clone it, then rename it:

```bash
make rename MODULE=github.com/acme/order-service
```

This rewrites the module path, every import and the README title. Without GitHub, `gonew` does the same:

```bash
go run golang.org/x/tools/cmd/gonew@latest github.com/naufalatha/nauron-go-template github.com/acme/order-service
cd order-service
```

The service name used in logs, traces and the Docker tag is the last part of the module path (`order-service`), so nothing else needs renaming.

## Run locally

```bash
make infra        # start Redis and RabbitMQ in Docker (RabbitMQ UI: http://localhost:15672, guest/guest)
make run-api      # HTTP on :8080; creates .env from .env.example on first run
make run-worker   # consumers; run in a second terminal
```

Try it:

```bash
curl -X POST localhost:8080/api/v1/examples \
  -H 'Content-Type: application/json' \
  -d '{"id":"1","name":"foo"}'
# {"success":true,"code":"OK","message":"success","data":{"id":"1","name":"foo"},"request_id":"..."}

curl localhost:8080/api/v1/examples/1
curl localhost:8080/health
```

The worker then logs `example created` for the message the API published.

`make infra-down` stops the containers.

## API

| Method | Path | Success | Errors |
|---|---|---|---|
| `POST` | `/api/v1/examples` | `201` with the created example | `400` invalid body, `409` id already exists |
| `GET` | `/api/v1/examples/:id` | `200` with the example | `404` not found |
| `GET` | `/health` | `200` | |

Every response uses the nauron envelope. Errors look like this:

```json
{ "success": false, "code": "NOT_FOUND", "message": "example not found", "request_id": "..." }
```

Send an `X-Request-ID` header to choose the request ID; otherwise one is generated. It is echoed in the response and appears in every log line for that request.

## Configuration

Set these as environment variables. `make run-*` loads them from `.env`.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port (api) |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `REDIS_ADDR` | **required** | e.g. `localhost:6379` |
| `REDIS_PASSWORD` | empty | |
| `REDIS_DB` | `0` | |
| `RABBITMQ_URL` | **required** | e.g. `amqp://guest:guest@localhost:5672/` |
| `CONSUMER_PREFETCH` | `10` | Unacknowledged messages a worker holds per queue |
| `OTEL_ENDPOINT` | empty (tracing off) | OTLP/HTTP collector `host:port`, e.g. `otel-collector:4318` |
| `OTEL_INSECURE` | `true` | Use plain HTTP to the collector |

## Project layout

```
cmd/api/main.go           api process: infra -> repository -> service -> handler -> routes
cmd/worker/main.go        worker process: queue -> consumer
internal/app/             shared wiring: service name, logger, tracer, signals, Redis and RabbitMQ clients
internal/model/           domain types and queue names, used by every layer
internal/handler/         HTTP edge: bind and validate the request -> call the service -> write the response
internal/consumer/        messaging edge: decode the message -> call the service
internal/service/         business logic and business errors; depends on interfaces only
internal/repository/      storage (Redis here); returns model types, knows nothing about HTTP
```

### Rules

- **Dependencies point inward:** `handler` and `consumer` call `service`. `service` depends on interfaces that `repository` implements. `service` never imports Redis, RabbitMQ or Fiber, so it is tested with fakes (`internal/service/example_test.go`).
- **The service owns its interfaces:** it declares the interfaces it needs (`ExampleRepository`, `Publisher`) in its own package.
- **Business errors live in `service`:** they are nauron `core/response` errors (`ErrExampleNotFound`, `ErrExampleExists`). Handlers just `return err`, and the error becomes the right status and envelope. Any other error becomes a 500 and is logged; its details are never sent to the client.
- **Request values come from `ctx`:** user ID, request ID and language are read with nauron `core/requestctx`. Services never read HTTP headers.
- **Wiring is plain constructor calls** in `cmd/*/main.go`. There is no DI container, so a missing dependency is a compile error.

## Adding a feature

For a new `order` feature:

1. `internal/model/order.go`: the domain type (and a queue name if it publishes events).
2. `internal/repository/order.go`: storage.
3. `internal/service/order.go`: business logic, plus `order_test.go`.
4. `internal/handler/order.go`: request DTOs and handlers.
5. Wire and route it in `cmd/api/main.go`.
6. For a new queue:
   - add a `rabbitx.Queue` in `app.MQ`
   - write a handler in `internal/consumer/`
   - register it in `cmd/worker/main.go`

To require a user on some routes, add `middleware.AuthUser()` (from `nauron/http/fiberx/middleware`) to a group: `srv.Group("/api/v1/me", middleware.AuthUser())`.

When you are done, delete the `example` files, and drop any infrastructure (Redis, RabbitMQ) the service does not use from `cmd/*/main.go`, `internal/app`, `.env.example` and `docker-compose.yml`.

## Commands

| Command | What it does |
|---|---|
| `make run-api` / `make run-worker` | Run a process locally with `.env` |
| `make test` | `go test ./...` |
| `make build` | Build `bin/api` and `bin/worker` |
| `make infra` / `make infra-down` | Start / stop local Redis and RabbitMQ |
| `make docker` | Build the image, tagged with the service name |

## Deploy

The image contains both binaries. It runs `/api` by default and listens on `8080`. Run the worker from the same image with `command: ["/worker"]`. Point liveness and readiness probes at `GET /health`.

## CI

`.github/workflows/ci.yml` runs `gofmt`, `go vet`, `go test -race` and `docker build` on every push to `main` and on pull requests. It needs no secrets.
