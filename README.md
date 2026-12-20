# nauron-go-template

**English** | [Bahasa Indonesia](README.id.md)

Starter for a new Go microservice built on [nauron](https://github.com/naufalatha/nauron). It comes with one working example feature: an HTTP API that saves data to Postgres and publishes an event to RabbitMQ, and a worker that consumes it. Copy the pattern for your own features, then delete the example.

## Features

- **Two processes, one Docker image:** `api` serves HTTP, `worker` consumes RabbitMQ messages. Each scales on its own.
- **Clear layers:** handler → service → repository. Business logic is unit-tested without Docker.
- **Postgres** with versioned SQL migrations.
- **RabbitMQ** with retries and a dead-letter queue. Messages are handled in parallel.
- **Ready for production:**
  - One JSON response format, with request validation.
  - Request ID, logs and tracing.
  - `/health` and `/ready` probes, and graceful shutdown.
- **CI** with tests against a real Postgres, a vulnerability scan and a Docker build.

## Create a new service

On GitHub, click **Use this template**, clone your new repository, then rename it:

```bash
make rename MODULE=github.com/acme/order-service
```

The service name in logs, traces and the Docker tag comes from the last part of the module path (`order-service`).

## Run locally

Requires Go 1.26+ and Docker.

```bash
make infra        # start Postgres and RabbitMQ (RabbitMQ UI: http://localhost:15672, guest/guest)
make migrate      # create the tables; if Postgres is still starting, wait a few seconds and retry
make run-api      # HTTP on :8080
make run-worker   # consumers, in a second terminal
```

Try it:

```bash
curl -X POST localhost:8080/api/v1/examples -H 'Content-Type: application/json' -d '{"id":"1","name":"foo"}'
# {"success":true,"code":"OK","message":"success","data":{"id":"1","name":"foo"},"request_id":"..."}

curl localhost:8080/api/v1/examples/1
```

The worker then logs `example created` with the same `request_id` as the POST response.

To see retries and the dead-letter queue, open the RabbitMQ UI and publish a message that is not JSON to the `example.created` queue. It is retried 3 times, 10 seconds apart, then lands in `example.created.dlq`.

## Project layout

```
cmd/api/              api process: wiring
cmd/worker/           worker process: queue -> consumer
internal/app/         shared setup: logger, tracing, Postgres and RabbitMQ clients
internal/model/       domain types and queue names
internal/handler/     HTTP, one folder per feature: routes.go lists its routes, one file per endpoint
internal/consumer/    RabbitMQ: decode the message, call the service
internal/service/     business logic and business errors
internal/repository/  database access
migrations/           SQL schema
```

Rules:
- `service` depends only on interfaces it declares itself, never on GORM, RabbitMQ or Fiber, so it is tested with fakes.
- Business errors are defined in `service` (for example `response.NotFound("example not found")`). Handlers just `return err`.
- User ID and request ID come from `ctx` (`requestctx.From(ctx)`), never from HTTP headers.
- Wiring is plain constructor calls in `cmd/*/main.go`, with no DI container.

## Adding a feature

For a new `order` feature:

1. `internal/model/order.go`: the domain type.
2. `migrations/00002_create_orders.sql`: the table (`-- +goose Up` / `-- +goose Down`), then `make migrate`.
3. `internal/repository/order.go`: database access.
4. `internal/service/order.go`: business logic, plus `order_test.go`.
5. `internal/handler/order/`: `handler.go` (struct and `New`), `routes.go` (the feature's routes) and one file per endpoint, such as `get.go` and `create.go`.
6. Wire it in `cmd/api/main.go`: `order.New(service.NewOrder(repository.NewOrder(db))).Routes(v1)`.
7. For a new queue: add it in `app.MQ`, write a handler in `internal/consumer/` and register it in `cmd/worker/main.go`.

For routes that need a logged-in user, add `middleware.AuthUser()` to the group in `Routes`: `api.Group("/orders", middleware.AuthUser())`.

When done, delete the `example` files and drop the infrastructure your service does not use.

## Configuration

Environment variables. `make run-*` loads them from `.env`, which is created from `.env.example`.

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | **required** | `postgres://postgres:postgres@localhost:5432/app?sslmode=disable` |
| `RABBITMQ_URL` | **required** | `amqp://guest:guest@localhost:5672/` |
| `PORT` | `8080` | api HTTP port |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `DB_MAX_IDLE` / `DB_MAX_OPEN` | `10` / `25` | Connection pool per process |
| `CONSUMER_WORKERS` | `4` | Parallel consumers per queue |
| `CONSUMER_PREFETCH` | `10` | Messages each consumer holds at once |
| `PROBE_PORT` | `8081` | worker's `/health` and `/ready` port |
| `OTEL_ENDPOINT` | empty (off) | Trace collector, e.g. `otel-collector:4318` |
| `OTEL_INSECURE` | `true` | Plain HTTP to the collector |

## Commands

| Command | What it does |
|---|---|
| `make run-api` / `make run-worker` | Run locally with `.env` |
| `make rename MODULE=...` | Rename the service to your module path |
| `make test` | Run the tests. The repository tests need a migrated Postgres in `DATABASE_TEST_URL`; without it they are skipped |
| `make infra` / `make infra-down` | Start / stop local Postgres and RabbitMQ |
| `make migrate` / `make migrate-down` | Apply migrations / roll back the last one |
| `make build` / `make docker` | Build the binaries / the Docker image |

## Deploy

One image holds both processes. It runs `/api` (port 8080) by default. Run the worker with `command: ["/worker"]` (probes on port 8081).

- **Probes:** liveness at `/health`, readiness at `/ready`, for both processes.
- **Shutdown:** add a `preStop` sleep (`sleep 5`) to the api so traffic stops before the server does.
- **Migrations:** run them before each rollout, for example as a Kubernetes Job: `goose -dir migrations postgres "$DATABASE_URL" up`.
- **Logs and traces:** logs are JSON on stdout, ready for an agent such as Grafana Alloy to send to Loki. Set `OTEL_ENDPOINT` to send traces to a collector, for example for Tempo or Jaeger.
- **Security:** put the api behind an API gateway that authenticates users and removes `X-User-ID` from client requests.
