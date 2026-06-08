# Panduan Mendapatkan Google Client ID & Client Secret

Berikut adalah langkah-langkah untuk mendapatkan kredensial OAuth2 dari Google Cloud Console:

### 1. Buat Proyek di Google Cloud Console
1. Buka [Google Cloud Console](https://console.cloud.google.com/).
2. Klik dropdown proyek di bagian atas (di sebelah logo "Google Cloud") dan klik **"New Project"**.
3. Beri nama proyek Anda (misal: `Go Cosmetics API`) dan klik **"Create"**.

### 2. Konfigurasi OAuth Consent Screen
Sebelum membuat kredensial, Anda harus mengatur layar persetujuan (consent screen):
1. Buka menu navigasi (garis tiga di pojok kiri atas) > **APIs & Services** > **OAuth consent screen**.
2. Pilih **User Type**:
   - Pilih **External** jika ingin bisa diakses oleh akun Gmail publik.
3. Klik **Create**.
4. Isi data yang diperlukan:
   - **App name**: Nama aplikasi Anda.
   - **User support email**: Email Anda.
   - **Developer contact information**: Email Anda.
5. Klik **Save and Continue** sampai selesai (untuk testing, Anda tidak perlu mengisi data lainnya).

### 3. Buat Kredensial OAuth 2.0
1. Di menu sebelah kiri, klik **Credentials**.
2. Klik **+ Create Credentials** di bagian atas dan pilih **OAuth client ID**.
3. Pilih **Application type**: **Web application**.
4. Isi detail berikut:
   - **Name**: (Bebas, misal: `Web Client API`).
   - **Authorized redirect URIs**: Tambahkan URL callback API Anda.
     - Contoh lokal: `http://localhost:8081/api/google-callback`.
5. Klik **Create**.

### 4. Simpan Client ID & Secret
1. Sebuah pop-up akan muncul menampilkan **Your Client ID** dan **Your Client Secret**.
2. Salin kedua nilai tersebut.
3. Masukkan nilai tersebut ke file `.env` Anda:
   ```env
   GOOGLE_CLIENT_ID=isi_dengan_client_id_anda
   GOOGLE_CLIENT_SECRET=isi_dengan_client_secret_anda
   GOOGLE_REDIRECT_URL=http://localhost:8081/api/google-callback
   ```

### 5. Catatan Penting
- Jika aplikasi masih dalam status "Testing" di OAuth Consent Screen, Anda harus mendaftarkan email pengetes di bagian **Test users**.
- Pastikan **Authorized redirect URIs** di console sama persis dengan yang ada di `.env`.
