# Struktur Proyek go-boilerplate

Proyek ini menggunakan arsitektur berbasis **Domain-Driven Design (DDD)** yang dipadukan dengan konsep **Clean Architecture**. Struktur direktori ini dirancang untuk memisahkan tanggung jawab (_separation of concerns_), memudahkan pengujian, dan menjaga agar _core business logic_ (domain) tidak bergantung pada teknologi eksternal seperti database atau framework framework.

## Visualisasi Struktur Folder

```text
.
├── cmd
│   └── api
├── config
├── docs
├── internal
│   ├── domain
│   │   ├── user
│   │         └── auth
│   ├── infrastructure
│   │   ├── container
│   │   ├── database
│   │   ├── redis
│   │   └── repository
│   │          └── user_repository.go
│   └── interfaces
│       └── http
│           ├── handler
│           └── middleware
│           └── router.go
```

## Penjelasan Detail Direktori

### `/cmd`

- **`/cmd/api`**: Merupakan _entry point_ (titik awal) dari aplikasi. Biasanya di dalamnya terdapat `main.go` yang bertugas untuk melakukan inisialisasi aplikasi, membaca konfigurasi, mengatur _dependency injection_, dan menjalankan server HTTP.

### `/config`

Direktori ini berisi kode untuk memuat dan mengelola konfigurasi aplikasi (misalnya memuat _environment variables_ dari file `.env`, pengaturan koneksi database, port server, dll).

### `/docs`

Berisi dokumen atau spesifikasi teknis proyek, misalnya file konfigurasi Swagger/OpenAPI untuk mendokumentasikan API.

### `/internal`

Direktori ini memanfaatkan fitur Go yang membatasi impor; package di dalam `/internal` hanya dapat digunakan oleh project ini sendiri dan tidak bisa di-import oleh repositori lain. Semua logika internal proyek berada di sini.

#### 1. `/internal/domain` (Core Business Logic)

Ini adalah jantung dari aplikasi. Layer ini mendefinisikan _Enterprise/Application Business Rules_. Layer ini **sama sekali tidak boleh tahu** tentang database, HTTP, atau UI.
Di sini didefinisikan entitas, dan _Use Case_ dari setiap domain bisnis:

- **`/auth`**: Domain untuk autentikasi (login, register, token).
- **`/user`**: Domain yang mengurus data pengguna/user.

Pada setiap folder domain, biasanya terdapat:

- **`entity.go`**: Definisi struktur data atau model dari domain tersebut.
- **`repository.go`**: Interface abstrak untuk berinteraksi dengan database (belum diimplementasikan teknologinya di sini).
- **`usecase.go`**: Berisi logika bisnis spesifik (_application logic_).

#### 2. `/internal/infrastructure` (Frameworks & Drivers)

Lapisan terluar yang berisi implementasi konkret dan berinteraksi dengan tools eksternal atau teknologi infrastruktur.

- **`/container`**: Tempat mengatur _Dependency Injection_ (DI). Mengurus _wiring_ atau penghubungan antara Repository, Usecase, dan Handler agar aplikasi siap dijalankan.
- **`/database`**: Kode untuk inisialisasi koneksi sistem ke database utama (MySQL/Postgres) beserta migrasinya.
- **`/redis`**: Konfigurasi dan inisialisasi koneksi ke Redis untuk keperluan _caching_ atau struktur data temporer.
- **`/repository`**: Implementasi konkret dari antarmuka (_interface_) repository yang ada di folder domain. Semua syntax eksekusi database spesifik (seperti query SQL atau GORM) ditulis murni di sini.

#### 3. `/internal/interfaces` (Interface Adapters)

Lapisan penerjemah (_adapter_) yang menjembatani antara _use case_ dengan dunia luar (seperti request pengguna).

- **`/http`**: Fokus untuk melayani permintaan dari antarmuka Web/HTTP.
  - **`/handler`**: Bertindak sebagai _controller_ HTTP. Tugasnya menerima request (JSON), melakukan validasi input, meneruskannya ke _usecase_ yang bersangkutan, dan mengembalikan HTTP response yang sesuai.
  - **`/middleware`**: Fungsi perantara yang dijalankan sebelum atau sesudah _handler_. Contohnya middleware autentikasi (memverifikasi token JWT), logging, dan CORS.
