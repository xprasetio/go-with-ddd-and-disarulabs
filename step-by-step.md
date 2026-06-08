Selesai, saya fokuskan implementasi POST /api/register dulu.
Yang Dibuat

- Endpoint aktif: POST /api/register di internal/interfaces/http/router.go:23
- Register sekarang:
  - validasi name, email, password
  - cek email sudah terdaftar
  - hash password dengan bcrypt
  - simpan user dengan role=user, provider=local, email_verified=false
  - generate OTP 6 digit
  - simpan OTP ke tabel email_verifications
  - kirim OTP via SMTP, atau log ke terminal jika SMTP belum dikonfigurasi

File Penting

- Logic register: internal/domain/user/usecase.go:31
- Generate OTP: internal/domain/user/usecase.go:123
- SMTP mailer: internal/infrastructure/email/smtp_mailer.go:1
- DI mailer: internal/infrastructure/container/container.go:62
- Config SMTP: config/config.go:22
- Handler response register: internal/interfaces/http/handler/auth_handler.go:15

Env Baru
Tambahkan ini ke .env jika ingin email benar-benar terkirim:

- SMTP_HOST
- SMTP_PORT
- SMTP_USERNAME
- SMTP_PASSWORD
- SMTP_FROM
  Kalau SMTP masih kosong, OTP akan muncul di log server.

Validasi

- Sudah menjalankan gofmt
- go test ./... berhasil pass.



1. Email Verification dengan OTP di Redis (internal/domain/user/otp_store.go, internal/infrastructure/redis/otp_store.go)
      - OTP disimpan di Redis dengan TTL 10 menit (format: email_verification:{email})
      - Tidak menyimpan ke database lagi

  2. Endpoint /api/verify-email (POST)
      - Verifikasi email dengan code yang dikirim
      - Langsung mengembalikan JWT (access + refresh token)
      - User tidak perlu login kedua kali

  3. Endpoint /api/login (POST)
      - Login dengan email & password
      - Mengembalikan user data + access & refresh token

  4. Endpoint /api/logout (POST - Protected)
      - Memerlukan Authorization header
      - Menghapus refresh token dari Redis

  5. Endpoint /api/profile (GET - Protected)
      - Mengambil profil user yang sudah login
      - Memerlukan Authorization header dengan Bearer token

  6. Refresh Token di Redis
      - Format: refresh_token:{userID}
      - TTL: 7 hari
      - Dihapus otomatis saat user logout

  📊 Alur Pengalaman Pengguna:

  1. Register → OTP dikirim ke email, disimpan di Redis
  2. Verify Email dengan code → Email terverifikasi + JWT langsung (seamless!)
  3. Login → Email & password → JWT
  4. Get Profile → Gunakan JWT
  5. Logout → Refresh token dihapus dari Redis


  Saat Anda mengakses GET /api/google-login, server tidak akan memberikan respons JSON. Sebaliknya, server akan melakukan HTTP
  Redirect (302) secara otomatis ke halaman login Google.

  Jika Anda menggunakan alat seperti Postman (atau browser), responsnya akan terlihat seperti ini:

  ### 1. Respons di Postman / HTTP Client

  Jika Anda mengikuti redirect, Anda akan melihat respons berikut:

  - Status Code: 302 Found
  - Header Location: Akan berisi URL otorisasi Google, contoh:

    https://accounts.google.com/o/oauth2/auth?access_type=offline&client_id=...&redirect_uri=http%3A%2F%2Flocalhost%3A8081%2Fapi%2Fgoogle-callback&response_type=code&scope=...&state=state

  ### 2. Apa yang terjadi setelahnya?

  Karena ini adalah web flow OAuth2, alurnya adalah:

  1. Request: Anda memanggil GET /api/google-login.
  2. Redirect: Server mengirim respons 302 Found ke browser/client untuk pindah ke halaman Google.
  3. User Interaction: Pengguna melakukan login di halaman Google.
  4. Callback: Google akan mengalihkan pengguna kembali ke aplikasi Anda (/api/google-callback) dengan menyertakan query parameter
     code.

  5. Final Response: Di endpoint /api/google-callback, barulah server Anda mengirim respons JSON (status 200 OK) seperti ini:

  {
    "email": "nama.user@gmail.com",
    "name": "Nama User",
    "picture": "https://lh3.googleusercontent.com/..."
  }

  Kesimpulan:
  Jika Anda mencoba mengakses /api/google-login di Postman dan tidak mengaktifkan "Follow redirects" di settings, Anda hanya akan
  melihat status 302 Found. Jika diaktifkan, Postman akan membawa Anda ke halaman login Google.