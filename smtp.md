# Panduan Setting SMTP

Aplikasi ini memakai SMTP untuk mengirim kode OTP/verifikasi email saat register.

Jika konfigurasi SMTP belum diisi, aplikasi tetap berjalan, tetapi kode OTP hanya ditampilkan di log server.

## 1. Environment Variables

Tambahkan konfigurasi berikut ke file `.env`:

```env
SMTP_HOST=
SMTP_PORT=587
SMTP_USERNAME=
SMTP_PASSWORD=
SMTP_FROM=
```

Penjelasan:

| Variable | Fungsi | Contoh |
| --- | --- | --- |
| `SMTP_HOST` | Host SMTP provider | `smtp.gmail.com` |
| `SMTP_PORT` | Port SMTP | `587` |
| `SMTP_USERNAME` | Username/login SMTP | `nama@gmail.com` |
| `SMTP_PASSWORD` | Password SMTP/App Password | `abcd efgh ijkl mnop` |
| `SMTP_FROM` | Email pengirim | `nama@gmail.com` |

## 2. Contoh Setting Gmail

Gmail tidak bisa memakai password akun biasa. Gunakan **App Password**.

### Langkah Membuat App Password Gmail

1. Buka akun Google.
2. Aktifkan **2-Step Verification**.
3. Buka **App Passwords**.
4. Pilih app `Mail` atau nama custom seperti `Go API`.
5. Copy password 16 karakter yang diberikan Google.
6. Pakai password tersebut sebagai `SMTP_PASSWORD`.

### Contoh `.env` Gmail

```env
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_google_app_password
SMTP_FROM=your_email@gmail.com
```

Catatan:

- Jangan gunakan password login Gmail biasa.
- Jangan commit `.env` ke repository.
- Jika email gagal terkirim, cek apakah App Password sudah benar dan 2-Step Verification aktif.

## 3. Contoh Setting Mailtrap Untuk Development

Mailtrap cocok untuk testing karena email tidak benar-benar dikirim ke inbox user asli.

### Langkah Mailtrap

1. Buat akun di Mailtrap.
2. Masuk ke project/inbox.
3. Pilih integrasi SMTP.
4. Copy host, port, username, dan password SMTP.

### Contoh `.env` Mailtrap

```env
SMTP_HOST=sandbox.smtp.mailtrap.io
SMTP_PORT=587
SMTP_USERNAME=your_mailtrap_username
SMTP_PASSWORD=your_mailtrap_password
SMTP_FROM=no-reply@example.com
```

## 4. Contoh Request Register

Jalankan server:

```bash
go run cmd/api/main.go
```

Kirim request:

```bash
curl -X POST http://localhost:8081/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "User Test",
    "email": "user@example.com",
    "password": "password123"
  }'
```

Jika berhasil, response akan seperti ini:

```json
{
  "message": "register success, verification code has been sent to email",
  "user": {
    "id": 1,
    "name": "User Test",
    "email": "user@example.com",
    "role": "user",
    "email_verified": false,
    "provider": "local",
    "created_at": "2026-06-08T10:00:00Z",
    "updated_at": "2026-06-08T10:00:00Z"
  }
}
```

## 5. Troubleshooting

### OTP Tidak Masuk Email

Cek log server. Jika muncul log seperti ini:

```text
verification code for user@example.com: 123456
```

berarti konfigurasi SMTP belum lengkap, sehingga aplikasi hanya menampilkan OTP di log.

### Error Authentication Failed

Penyebab umum:

- `SMTP_USERNAME` salah.
- `SMTP_PASSWORD` salah.
- Gmail belum memakai App Password.
- 2-Step Verification Gmail belum aktif.

### Error Connection Refused / Timeout

Penyebab umum:

- `SMTP_HOST` salah.
- `SMTP_PORT` salah.
- Jaringan/server memblokir koneksi SMTP.
- Provider hosting memblokir port SMTP.

## 6. Rekomendasi Production

Untuk production, gunakan provider email transactional seperti:

- Amazon SES
- SendGrid
- Mailgun
- Postmark
- Brevo

Hindari memakai Gmail pribadi untuk production karena limit dan risiko deliverability.
