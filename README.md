# goguard-limiter

Custom HTTP rate limiter middleware in Go.

## Struktur Project

- `pkg/limiter` - core limiter interface dan implementasi algoritma
- `pkg/middleware` - HTTP middleware untuk `net/http` dan `gin`
- `cmd/api` - contoh aplikasi server demo
- `tests` - unit test untuk memverifikasi limiter

## Setup

1. Pastikan Go sudah terinstal (Go 1.22 atau lebih baru).
2. Jalankan:

```bash
go mod tidy
```

3. Jalankan server demo:

```bash
go run ./cmd/api
```

4. Jalankan test:

```bash
go test ./...
```

## Algoritma yang didukung

- Token Bucket (in-memory menggunakan goroutine dan channel)
- Leaky Bucket (menggunakan Redis via `go-redis/v9`)

## Catatan

- Untuk menjalankan contoh Redis, pastikan Redis sedang berjalan pada `localhost:6379`.
- Middleware mendukung `net/http` dan `gin`.
