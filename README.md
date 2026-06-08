# Go Cosmetic API

API backend  menggunakan Go, Echo Framework, PostgreSQL (Raw SQL), dan Redis.

## Fitur Utama

- **DDD Architecture**: Layered architecture (Domain, Usecase, Repository, Handler).
- **RBAC (Role Based Access Control)**: Middleware untuk Admin/Superadmin.
- **Authentication**: JWT Access & Refresh token dengan Redis session.
- **Swagger Documentation**: Terintegrasi di `/swagger/index.html`.

## Persyaratan

- Docker & Docker Compose
- Go 1.21+ (jika menjalankan lokal tanpa Docker)

## Cara Menjalankan Menggunakan Docker (Rekomendasi)

1. **Clone repository ini** (jika belum).
2. **Jalankan Docker Compose**:

   ```bash
   docker-compose up --build
   ```

   Perintah ini akan menjalankan:
   - Go API di port `8081`
   - PostgreSQL di port `5433` (internal `5432`)
   - Redis di port `6380` (internal `6379`)

3. **Migrasi Database**:
   Gunakan file `schema_db.md` sebagai referensi untuk membuat tabel di PostgreSQL jika belum ada. Anda bisa masuk ke container postgres:

   ```bash
   docker-compose exec db psql -U postgres -d go_cosmetics
   ```

4. **Akses Swagger**:
   Buka browser dan akses: `http://localhost:8081/swagger/index.html`

## Cara Menjalankan Secara Lokal

1. **Konfigurasi .env**:
   Salin `.env.example` ke `.env` (pastikan host DB dan Redis mengarah ke `localhost`).
2. **Install dependensi**:
   ```bash
   go mod tidy
   ```
3. **Jalankan aplikasi**:
   ```bash
   go run cmd/api/main.go
   ```

## Struktur Project

- `cmd/api/`: Entry point aplikasi.
- `internal/domain/`: Business logic dan interface (Entities, Repository Interfaces, Usecases).
- `internal/infrastructure/`: Implementasi teknis (Database, Redis, DI Container, Repositories).
- `internal/interfaces/http/`: Web layer (Handlers, Middlewares, Router).
- `docs/`: Dokumentasi Swagger yang di-generate otomatis.

## Kontribusi

Silakan buat Pull Request atau buka Issue untuk saran dan perbaikan.
