# nauron-go-template

[English](README.md) | **Bahasa Indonesia**

Template awal untuk microservice Go baru yang dibangun di atas [nauron](https://github.com/naufalatha/nauron). Template ini berisi satu fitur contoh yang sudah jalan: API HTTP yang menyimpan data ke Postgres dan mem-publish event ke RabbitMQ, serta worker yang meng-consume event itu. Tiru polanya untuk fitur kamu sendiri, lalu hapus contohnya.

## Fitur

- **Dua proses, satu image Docker:** `api` melayani HTTP, `worker` meng-consume pesan RabbitMQ. Masing-masing bisa di-scale sendiri.
- **Layer yang jelas:** handler → service → repository. Logika bisnis di-unit-test tanpa Docker.
- **Postgres** dengan migrasi SQL berversi.
- **RabbitMQ** dengan retry dan dead-letter queue. Pesan diproses secara paralel.
- **Siap production:**
  - Satu format respons JSON, dengan validasi request.
  - Request ID, log dan tracing.
  - Probe `/health` dan `/ready`, serta graceful shutdown.
- **CI** dengan test terhadap Postgres sungguhan, scan kerentanan dan build Docker.

## Membuat service baru

Di GitHub, klik **Use this template**, clone repo barumu, lalu ganti namanya:

```bash
make rename MODULE=github.com/acme/order-service
```

Nama service di log, trace dan tag Docker diambil dari bagian terakhir module path (`order-service`).

## Menjalankan di lokal

Membutuhkan Go 1.26+ dan Docker.

```bash
make infra        # jalankan Postgres dan RabbitMQ (UI RabbitMQ: http://localhost:15672, guest/guest)
make migrate      # buat tabel; kalau Postgres belum siap, tunggu beberapa detik lalu ulangi
make run-api      # HTTP di :8080
make run-worker   # consumer, di terminal kedua
```

Coba:

```bash
curl -X POST localhost:8080/api/v1/examples -H 'Content-Type: application/json' -d '{"id":"1","name":"foo"}'
# {"success":true,"code":"OK","message":"success","data":{"id":"1","name":"foo"},"request_id":"..."}

curl localhost:8080/api/v1/examples/1
```

Setelah itu worker mencatat `example created` di log, dengan `request_id` yang sama seperti respons POST.

Untuk melihat retry dan dead-letter queue, buka UI RabbitMQ dan publish pesan yang bukan JSON ke queue `example.created`. Pesan itu diulang 3 kali dengan jeda 10 detik, lalu masuk ke `example.created.dlq`.

## Struktur project

```
cmd/api/              proses api: wiring
cmd/worker/           proses worker: queue -> consumer
internal/app/         setup bersama: logger, tracing, client Postgres dan RabbitMQ
internal/model/       tipe domain dan nama queue
internal/handler/     HTTP, satu folder per fitur: routes.go berisi route-nya, satu file per endpoint
internal/consumer/    RabbitMQ: decode pesan, panggil service
internal/service/     logika bisnis dan error bisnis
internal/repository/  akses database
migrations/           skema SQL
```

Aturan:
- `service` hanya bergantung pada interface yang ia deklarasikan sendiri, tidak pernah pada GORM, RabbitMQ atau Fiber, sehingga bisa di-test dengan fake.
- Error bisnis didefinisikan di `service` (misalnya `response.NotFound("example not found")`). Handler cukup `return err`.
- User ID dan request ID diambil dari `ctx` (`requestctx.From(ctx)`), tidak pernah dari header HTTP.
- Wiring berupa pemanggilan constructor biasa di `cmd/*/main.go`, tanpa DI container.

## Menambah fitur

Untuk fitur baru `order`:

1. `internal/model/order.go`: tipe domain.
2. `migrations/00002_create_orders.sql`: tabelnya (`-- +goose Up` / `-- +goose Down`), lalu `make migrate`.
3. `internal/repository/order.go`: akses database.
4. `internal/service/order.go`: logika bisnis, plus `order_test.go`.
5. `internal/handler/order/`: `handler.go` (struct dan `New`), `routes.go` (route fitur ini) dan satu file per endpoint, misalnya `get.go` dan `create.go`.
6. Sambungkan di `cmd/api/main.go`: `order.New(service.NewOrder(repository.NewOrder(db))).Routes(v1)`.
7. Untuk queue baru: tambahkan di `app.MQ`, tulis handler di `internal/consumer/` dan daftarkan di `cmd/worker/main.go`.

Untuk route yang butuh user login, tambahkan `middleware.AuthUser()` ke group di `Routes`: `api.Group("/orders", middleware.AuthUser())`.

Setelah selesai, hapus file `example` dan buang infrastruktur yang tidak dipakai service-mu.

## Konfigurasi

Environment variable. `make run-*` memuatnya dari `.env`, yang dibuat dari `.env.example`.

| Variable | Default | Keterangan |
|---|---|---|
| `DATABASE_URL` | **wajib** | `postgres://postgres:postgres@localhost:5432/app?sslmode=disable` |
| `RABBITMQ_URL` | **wajib** | `amqp://guest:guest@localhost:5672/` |
| `PORT` | `8080` | Port HTTP api |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `DB_MAX_IDLE` / `DB_MAX_OPEN` | `10` / `25` | Connection pool per proses |
| `CONSUMER_WORKERS` | `4` | Jumlah consumer paralel per queue |
| `CONSUMER_PREFETCH` | `10` | Jumlah pesan yang dipegang tiap consumer sekaligus |
| `PROBE_PORT` | `8081` | Port `/health` dan `/ready` milik worker |
| `OTEL_ENDPOINT` | kosong (mati) | Collector trace, mis. `otel-collector:4318` |
| `OTEL_INSECURE` | `true` | HTTP biasa ke collector |

## Perintah

| Perintah | Fungsi |
|---|---|
| `make run-api` / `make run-worker` | Jalankan di lokal dengan `.env` |
| `make rename MODULE=...` | Ganti nama service sesuai module path kamu |
| `make test` | Jalankan test. Test repository butuh Postgres yang sudah dimigrasi di `DATABASE_TEST_URL`; tanpa itu test-nya dilewati |
| `make infra` / `make infra-down` | Nyalakan / matikan Postgres dan RabbitMQ lokal |
| `make migrate` / `make migrate-down` | Terapkan migrasi / batalkan migrasi terakhir |
| `make build` / `make docker` | Build binary / image Docker |

## Deploy

Satu image berisi kedua proses. Defaultnya menjalankan `/api` (port 8080). Jalankan worker dengan `command: ["/worker"]` (probe di port 8081).

- **Probe:** liveness ke `/health`, readiness ke `/ready`, untuk kedua proses.
- **Shutdown:** tambahkan `preStop` sleep (`sleep 5`) di api supaya traffic berhenti sebelum server berhenti.
- **Migrasi:** jalankan sebelum setiap rollout, misalnya sebagai Kubernetes Job: `goose -dir migrations postgres "$DATABASE_URL" up`.
- **Log dan trace:** log berupa JSON di stdout, siap dikirim ke Loki oleh agent seperti Grafana Alloy. Isi `OTEL_ENDPOINT` untuk mengirim trace ke collector, misalnya untuk Tempo atau Jaeger.
- **Keamanan:** taruh api di belakang API gateway yang mengautentikasi user dan menghapus `X-User-ID` dari request client.
