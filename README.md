# Transpara — Sistem Manajemen Kas dan Transparansi Keuangan Kelompok

**Transpara (Transparent Group Financial Management System)** adalah sistem pengelolaan keuangan kelompok berbasis REST API untuk meningkatkan transparansi, akuntabilitas, dan pengawasan terhadap aktivitas keuangan kelompok atau organisasi.

Backend dikembangkan menggunakan **Go (Golang)** dengan pendekatan **Clean Architecture**. Sistem menggunakan PostgreSQL sebagai database utama, Redis sebagai message broker untuk background job, dan Docker untuk menjalankan layanan pendukung.

Bendahara dapat mengelola kas dan aktivitas keuangan, sedangkan anggota dapat memantau kondisi keuangan, melihat transaksi, dan memberikan persetujuan terhadap pengajuan pengeluaran.

---

## Anggota Tim dan Pembagian Modul

| Anggota | Peran | Modul |
|---|---|---|
| Naisya Gina Azzahra (434241068) | Git Master | Modul Autentikasi dan Keamanan |
| Bunga Lala Sal Sabila (434241066) | Developer | Modul Transaksi Keuangan, Background Email Notification, dan In-App Notification |
| Naily Nugraheni (434241086) | Developer | Modul Anggaran dan Voting |

---

## Role pada Sistem

| Role | Hak Akses Utama |
|---|---|
| Bendahara (Admin) | Mengelola data anggota, transaksi, anggaran, pengajuan pengeluaran, dan laporan |
| Anggota (User) | Melihat saldo dan riwayat transaksi, memantau iuran, mengunggah bukti pembayaran, mengajukan reimbursement, dan memberikan persetujuan pengeluaran |

---

## Fitur Sistem

| No. | Fitur | Role | Status |
|---|---|---|---|
| 1 | Registrasi, verifikasi OTP, dan login | Semua | Berjalan |
| 2 | Manajemen transaksi keuangan | Bendahara | Berjalan |
| 3 | Perencanaan dan pengawasan anggaran | Bendahara | Berjalan |
| 4 | Pengajuan dan persetujuan pengeluaran (voting) | Bendahara, Anggota | Berjalan |
| 5 | Manajemen iuran anggota | Bendahara, Anggota | Rencana |
| 6 | Reimbursement | Bendahara, Anggota | Rencana |
| 7 | Laporan dan audit trail | Bendahara, Anggota | Rencana |
| 8 | Background Email Notification | Sistem | Implementasi |
| 9 | In-App Notification | Semua pengguna terautentikasi | Endpoint tersedia |

---

## Teknologi yang Digunakan

| Teknologi | Fungsi |
|---|---|
| Go (Golang) | Bahasa pemrograman utama backend |
| Fiber v2 | Framework untuk membangun REST API |
| PostgreSQL | Database relasional utama |
| lib/pq | Driver Go untuk koneksi PostgreSQL |
| Redis | Message broker untuk antrean background task |
| Asynq | Mengelola antrean dan pemrosesan background job |
| Docker | Menjalankan Redis dalam container |
| JWT | Autentikasi dan otorisasi pengguna |
| bcrypt | Hashing password dan OTP |
| Go Playground Validator | Validasi input request |
| Gmail SMTP | Pengiriman email |
| Swagger | Dokumentasi dan pengujian REST API |
| godotenv | Membaca konfigurasi dari file `.env` |

### Arsitektur Teknologi

- **Go dan Fiber:** Menangani request HTTP, routing, middleware, serta proses backend.
- **PostgreSQL:** Menyimpan data pengguna, transaksi, anggaran, voting, token, dan notifikasi.
- **Redis dan Asynq:** Mengelola antrean email agar pengiriman berjalan secara asynchronous tanpa menghambat request utama.
- **Docker:** Menjalankan Redis dalam container sehingga tidak perlu instalasi Redis secara manual.
- **Swagger:** Mempermudah developer memahami dan menguji endpoint API.

---

## Rancangan Database

| Tabel | Kolom Utama | Status |
|---|---|---|
| users | id, name, email, phone, password_hash, is_verified, role, created_at, updated_at | Ada |
| otp_tokens | id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at | Ada |
| login_attempts | id, email, attempts, blocked_until, last_attempt_at, created_at | Ada |
| token_blacklist | id, token, expired_at, created_at | Ada |
| budgets | Data pos anggaran, batas dana, dan periode | Ada |
| expense_requests | Data pengajuan dana beserta status | Ada |
| expense_votes | Data suara setuju atau tolak | Ada |
| categories | id, name, type, created_at, updated_at | Ada |
| transactions | id, category_id, created_by, expense_request_id, type, amount, description, transaction_date, created_at, updated_at | Ada |
| refresh_tokens | Data refresh token pengguna | Ada |
| password_reset_otps | Data OTP untuk reset password | Ada |
| notifications | id, user_id, title, message, notification_type, related_id, is_read, created_at | Ada |

Sistem melayani satu kelompok sehingga tidak menggunakan kolom `group_id`.

---

## Struktur Proyek

```text
transpara-backend/
├── main.go
├── app/
│   ├── model/
│   ├── repository/
│   └── service/
├── config/
│   └── config.go
├── database/
│   ├── postgres.go
│   └── migrations/
│       ├── 001_create_users_table.sql
│       ├── 002_add_verified_to_users.sql
│       ├── 003_create_otp_tokens_table.sql
│       ├── 004_create_budgets_table.sql
│       ├── 005_create_expense_requests_table.sql
│       ├── 006_create_expense_votes_table.sql
│       ├── 007_add_role_to_users.sql
│       ├── 008_create_categories_table.sql
│       ├── 009_create_transactions_table.sql
│       ├── 010_add_phone_to_users.sql
│       ├── 011_create_login_attempts_table.sql
│       ├── 012_create_token_blacklist_table.sql
│       ├── 013_create_refresh_tokens_table.sql
│       ├── 014_create_password_reset_otps_table.sql
│       └── 015_create_notifications_table.sql
├── helper/
│   ├── jwt.go
│   ├── email/
│   │   └── smtp.go
│   └── notification/
│       ├── task.go
│       └── worker.go
├── middleware/
├── route/
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── .env.example
├── go.mod
├── go.sum
└── README.md
```

---

## Cara Menjalankan Project

### 1. Clone Repository

```bash
git clone https://github.com/naisyazh/transpara-backend.git
cd transpara-backend
```

### 2. Konfigurasi Environment

Salin file `.env.example` menjadi `.env`.

```env
APP_PORT=8080
APP_NAME=Transpara API

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=your_password_here
DB_NAME=transpara

JWT_SECRET=ganti_dengan_secret_yang_kuat_dan_panjang
JWT_ISSUER=transpara-api
JWT_EXPIRED_HOUR=24

SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_gmail_app_password
SMTP_SENDER_NAME=Transpara

REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

Sesuaikan konfigurasi database, SMTP, dan Redis dengan lingkungan masing-masing.

**Catatan keamanan:**
- Jangan mengunggah file `.env` yang berisi credential asli ke GitHub.
- Gunakan Gmail App Password untuk SMTP, bukan password akun Gmail biasa.
- Gunakan JWT secret yang kuat dan jangan membagikannya kepada orang lain.

### 3. Membuat Database PostgreSQL

Buka pgAdmin atau terminal PostgreSQL, kemudian jalankan:

```sql
CREATE DATABASE transpara;
```

Pastikan username dan password PostgreSQL sesuai dengan konfigurasi `.env`.

### 4. Menjalankan Database Migration

Seluruh file migration tersedia pada direktori:

```text
database/migrations/
```

Jalankan setiap file migration secara berurutan menggunakan PostgreSQL.

Contoh:

```bash
psql -U postgres -d transpara -f database/migrations/001_create_users_table.sql
```

Lanjutkan hingga migration terakhir:

```bash
psql -U postgres -d transpara -f database/migrations/015_create_notifications_table.sql
```

Pastikan setiap migration berhasil sebelum menjalankan migration berikutnya.

**Catatan:** Migration menggunakan sintaks PostgreSQL. Perintah `USE` dan `SOURCE` milik MySQL tidak digunakan.

### 5. Menjalankan Redis dengan Docker

Redis digunakan sebagai message broker untuk background email notification.

Pastikan Docker Desktop sudah berjalan, kemudian jalankan:

```bash
docker run -d --name transpara-redis -p 6379:6379 redis:7-alpine
```

Periksa container:

```bash
docker ps
```

Tes koneksi Redis:

```bash
docker exec -it transpara-redis redis-cli ping
```

Jika berhasil, akan muncul:

```text
PONG
```

Jika container sudah pernah dibuat tetapi berhenti, jalankan:

```bash
docker start transpara-redis
```

### 6. Mengunduh Dependency

Jalankan:

```bash
go mod tidy
```

Perintah tersebut memastikan dependency yang dibutuhkan tersedia berdasarkan `go.mod`.

### 7. Menjalankan Backend

Pastikan PostgreSQL dan Redis sudah berjalan. Kemudian jalankan:

```bash
go run main.go
```

Backend berjalan pada:

```text
http://localhost:8080
```

Background email worker juga dijalankan oleh aplikasi sesuai konfigurasi implementasinya.

---

## Dokumentasi API (Swagger)

Transpara menyediakan dokumentasi REST API menggunakan Swagger.

**URL Swagger:**

```text
http://localhost:8080/swagger/index.html
```

Cara menggunakan Swagger:

1. Jalankan backend dengan `go run main.go`.
2. Buka halaman Swagger.
3. Pilih endpoint yang ingin diuji.
4. Klik **Try it out**.
5. Untuk endpoint yang memerlukan autentikasi, klik **Authorize**.
6. Masukkan JWT dengan format:

```text
Bearer <token>
```

7. Isi parameter atau request body.
8. Klik **Execute**.

Dokumentasi mencakup modul autentikasi, anggaran, voting, kategori, transaksi, dan notifikasi sesuai endpoint yang terdaftar.

---

## Modul Autentikasi dan Keamanan

Modul autentikasi bertanggung jawab atas registrasi pengguna, verifikasi OTP, login, serta pengelolaan akses menggunakan JWT.

### Endpoint

| Method | Endpoint | Akses | Deskripsi |
|---|---|---|---|
| POST | `/api/v1/auth/register` | Publik | Registrasi pengguna dan pengiriman OTP |
| POST | `/api/v1/auth/verify-otp` | Publik | Verifikasi akun dengan OTP |
| POST | `/api/v1/auth/resend-otp` | Publik | Mengirim ulang OTP |
| POST | `/api/v1/auth/login` | Publik | Login dan mendapatkan JWT |
| POST | `/api/v1/auth/forgot-password` | Publik | Meminta OTP reset password |
| POST | `/api/v1/auth/reset-password` | Publik | Mengatur password baru |
| POST | `/api/v1/auth/logout` | Login | Logout dan invalidasi token |
| POST | `/api/v1/auth/refresh` | Sesuai implementasi | Memperbarui access token |
| GET | `/api/v1/auth/me` | Login | Mengambil data pengguna berdasarkan token |
| GET | `/api/v1/auth/profile` | Login | Melihat profil pengguna |
| PUT | `/api/v1/auth/profile` | Login | Memperbarui nama dan nomor telepon |
| PUT | `/api/v1/auth/change-password` | Login | Mengubah password |

### Fitur Keamanan

- OTP enam digit dibuat menggunakan `crypto/rand`.
- OTP disimpan dalam bentuk bcrypt hash.
- OTP berlaku selama lima menit dan memiliki batas percobaan sesuai implementasi.
- Rate limiting login membatasi percobaan login gagal.
- Token blacklist menyimpan token yang sudah logout.
- Refresh token digunakan untuk memperbarui access token.
- Password pengguna disimpan dalam bentuk hash, bukan plaintext.

Setelah login, gunakan header:

```text
Authorization: Bearer <token>
```

### Contoh Request Register

`POST /api/v1/auth/register`

```json
{
  "name": "Naisya",
  "email": "naisya@gmail.com",
  "password": "password123"
}
```

### Contoh Request Login

`POST /api/v1/auth/login`

```json
{
  "email": "naisya@gmail.com",
  "password": "password123"
}
```

---

## Modul Anggaran dan Voting

Modul anggaran dan voting digunakan untuk merencanakan penggunaan dana serta memastikan pengeluaran mendapatkan persetujuan anggota.

### Endpoint

| Method | Endpoint | Akses | Deskripsi |
|---|---|---|---|
| GET | `/api/v1/budgets` | Login | Melihat daftar anggaran |
| GET | `/api/v1/budgets/:id` | Login | Melihat detail anggaran |
| POST | `/api/v1/budgets` | Bendahara | Membuat anggaran |
| PUT | `/api/v1/budgets/:id` | Bendahara | Mengubah anggaran |
| GET | `/api/v1/expense-requests` | Login | Melihat daftar pengajuan |
| GET | `/api/v1/expense-requests/:id` | Login | Melihat detail pengajuan |
| POST | `/api/v1/expense-requests` | Login | Membuat pengajuan dana |
| POST | `/api/v1/expense-requests/:id/vote` | Login | Memberikan suara |

### Contoh Membuat Anggaran

`POST /api/v1/budgets`

```json
{
  "name": "Kegiatan Bakti Sosial",
  "description": "Dana untuk kegiatan bulan November",
  "max_amount": 1000000,
  "start_date": "2026-11-01",
  "end_date": "2026-11-30"
}
```

### Contoh Membuat Pengajuan Dana

`POST /api/v1/expense-requests`

```json
{
  "budget_id": 1,
  "title": "Beli konsumsi",
  "amount": 500000,
  "reason": "Konsumsi untuk peserta kegiatan"
}
```

### Contoh Voting

`POST /api/v1/expense-requests/:id/vote`

```json
{
  "vote": "yes"
}
```

Nilai vote dapat berupa `yes` atau `no`.

### Aturan Bisnis

- Hanya bendahara yang dapat membuat dan mengubah pos anggaran.
- Pengajuan dana harus menggunakan pos anggaran yang tersedia.
- Status awal pengajuan adalah `pending`.
- Satu anggota hanya dapat memberikan satu suara untuk setiap pengajuan.
- Voting hanya dapat dilakukan selama status pengajuan masih `pending`.
- Status pengajuan berubah berdasarkan hasil voting sesuai aturan mayoritas yang diterapkan.
- Pengeluaran hanya dapat dicairkan apabila pengajuan berstatus `approved`.
- Proses voting menggunakan database transaction untuk menjaga konsistensi data.

---

## Modul Transaksi Keuangan

Modul transaksi digunakan untuk mencatat pemasukan dan pengeluaran kas kelompok.

Bendahara dapat membuat transaksi, sedangkan anggota dapat melihat daftar transaksi dan ringkasan saldo.

### Endpoint

| Method | Endpoint | Akses | Deskripsi |
|---|---|---|---|
| GET | `/api/v1/categories` | Login | Melihat kategori |
| POST | `/api/v1/categories` | Bendahara | Membuat kategori |
| GET | `/api/v1/transactions` | Login | Melihat daftar transaksi |
| GET | `/api/v1/transactions/summary` | Login | Melihat ringkasan saldo |
| GET | `/api/v1/transactions/:id` | Login | Melihat detail transaksi |
| POST | `/api/v1/transactions` | Bendahara | Membuat transaksi |

### Contoh Membuat Kategori

`POST /api/v1/categories`

```json
{
  "name": "Sponsor",
  "type": "income"
}
```

### Contoh Mencatat Pemasukan

`POST /api/v1/transactions`

```json
{
  "type": "income",
  "category_id": 1,
  "amount": 2000000,
  "description": "Iuran bulan November",
  "transaction_date": "2026-11-15"
}
```

### Contoh Mencatat Pengeluaran

```json
{
  "type": "expense",
  "category_id": 4,
  "expense_request_id": 1,
  "description": "Konsumsi kegiatan",
  "transaction_date": "2026-11-15"
}
```

Nominal pengeluaran diambil dari pengajuan dana yang sudah disetujui.

### Ringkasan Saldo

`GET /api/v1/transactions/summary`

Contoh response:

```json
{
  "total_income": 2000000,
  "total_expense": 500000,
  "balance": 1500000
}
```

### Filter Transaksi

| Parameter | Keterangan |
|---|---|
| type | Filter `income` atau `expense` |
| category_id | Filter berdasarkan kategori |
| from | Tanggal awal dengan format `YYYY-MM-DD` |
| to | Tanggal akhir dengan format `YYYY-MM-DD` |

### Aturan Bisnis

- Hanya bendahara yang dapat mencatat transaksi.
- Kategori harus tersedia dan sesuai dengan tipe transaksi.
- Pemasukan wajib memiliki nominal lebih dari nol.
- Pengeluaran wajib terhubung dengan pengajuan dana berstatus `approved`.
- Nominal pengeluaran diambil dari pengajuan dana.
- Satu pengajuan hanya dapat dicairkan satu kali.
- Saldo dihitung dari total pemasukan dikurangi total pengeluaran.

---

## Modul Notifikasi

Transpara menyediakan dua jenis notifikasi, yaitu **Background Email Notification** dan **In-App Notification**.

### 1. Background Email Notification

Background Email Notification digunakan untuk mengirim email secara asynchronous sehingga proses pengiriman tidak menghambat request utama API.

#### Teknologi

| Teknologi | Fungsi |
|---|---|
| Asynq | Mengelola antrean background task |
| Redis | Menyimpan antrean task |
| Gmail SMTP | Mengirim email |
| Background Worker | Memproses task dari antrean |

#### Jenis Notifikasi Email

| No. | Aktivitas | Penerima |
|---|---|---|
| 1 | Pengajuan dana baru | Anggota terverifikasi |
| 2 | Hasil voting | Anggota terverifikasi |
| 3 | Transaksi baru | Anggota terverifikasi |

#### Alur Pengiriman

1. Pengguna melakukan aktivitas melalui API.
2. Service memproses dan menyimpan data ke PostgreSQL.
3. Service membuat task notifikasi email.
4. Task dimasukkan ke antrean Redis menggunakan Asynq.
5. Background worker mengambil task.
6. Worker memanggil layanan Gmail SMTP.
7. Jika terjadi kegagalan, Asynq dapat mencoba mengirim ulang sesuai konfigurasi retry.

#### Komponen Implementasi

| Komponen | Lokasi | Fungsi |
|---|---|---|
| Email Task | `helper/notification/task.go` | Membuat dan memasukkan task ke antrean |
| Email Worker | `helper/notification/worker.go` | Memproses task |
| Email Service | `helper/email/smtp.go` | Mengirim email melalui SMTP |
| Expense Service | `app/service/expense_service.go` | Memicu notifikasi pengajuan dan voting |
| Transaction Service | `app/service/transaction_service.go` | Memicu notifikasi transaksi |

#### Menjalankan Background Worker

Worker dijalankan melalui aplikasi:

```bash
go run main.go
```

Pastikan Redis dan konfigurasi SMTP sudah tersedia.

### 2. In-App Notification

In-App Notification menyimpan pemberitahuan langsung ke PostgreSQL agar pengguna dapat melihat notifikasi melalui endpoint API.

#### Struktur Data

| Kolom | Keterangan |
|---|---|
| id | ID notifikasi |
| user_id | ID pengguna penerima |
| title | Judul notifikasi |
| message | Isi notifikasi |
| notification_type | Jenis notifikasi |
| related_id | ID data terkait |
| is_read | Status sudah dibaca |
| created_at | Waktu notifikasi dibuat |

#### Endpoint

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/api/v1/notifications` | Mengambil notifikasi milik pengguna |
| GET | `/api/v1/notifications/unread-count` | Menghitung notifikasi belum dibaca |
| PATCH | `/api/v1/notifications/:id/read` | Menandai satu notifikasi dibaca |
| PATCH | `/api/v1/notifications/read-all` | Menandai seluruh notifikasi dibaca |

#### Komponen Implementasi

| Komponen | Lokasi | Fungsi |
|---|---|---|
| Notification Model | `app/model/notification.go` | Struktur data dan kontrak repository |
| Notification Repository | `app/repository/notification_repository.go` | Operasi database |
| Notification Service | `app/service/notification_service.go` | Logika bisnis notifikasi |
| Notification Route | `route/notification_route.go` | Endpoint notifikasi |
| Notification Migration | `database/migrations/015_create_notifications_table.sql` | Membuat tabel notifikasi |

Setiap pengguna hanya dapat melihat dan mengubah notifikasi miliknya sendiri berdasarkan identitas pengguna dari JWT.

**Catatan:** Ketersediaan endpoint notifikasi tidak otomatis berarti seluruh aktivitas sudah menghasilkan notifikasi. Integrasi pemicu notifikasi pada service terkait mengikuti implementasi yang sudah aktif.

---

## Pengujian API

Pengujian dapat dilakukan melalui Swagger atau Postman.

### Pengujian Transaksi

Urutan pengujian:

1. Login menggunakan akun bendahara.
2. Membuat kategori pemasukan dan pengeluaran.
3. Mencatat pemasukan.
4. Membuat pos anggaran.
5. Membuat pengajuan dana.
6. Login menggunakan akun anggota.
7. Melakukan voting sampai pengajuan disetujui.
8. Login kembali menggunakan akun bendahara.
9. Mencairkan dana melalui transaksi.
10. Memeriksa ringkasan saldo.

### Pengujian Notifikasi

1. Pastikan Redis berjalan.
2. Pastikan konfigurasi SMTP sudah benar.
3. Jalankan backend.
4. Lakukan aktivitas yang memicu email notification.
5. Periksa log background worker.
6. Periksa email penerima.

---

## Alur Kerja Tim (Git)

Setiap anggota bekerja pada branch sesuai modul masing-masing.

Contoh branch:

```text
feat/transaksikeuangan-domain
feat/swagger-documentation
feat/background-notification
feat/in-app-notification
fitur-anggaran-voting
refactor/migrate-mysql-to-postgresql
```

Ketentuan kerja Git:

1. Setiap anggota mengembangkan fitur pada branch masing-masing.
2. Buat commit dengan pesan yang jelas.

Contoh:

```bash
git add .
git commit -m "feat(domain): add transaction entity"
```

3. Push branch ke repository GitHub.

```bash
git push origin nama-branch
```

4. Buat Pull Request menuju branch `main`.
5. Git Master melakukan review.
6. Pull Request digabungkan menggunakan opsi **Create a merge commit** sesuai alur kerja tim.
7. Jangan commit file `.env` atau credential asli.

---

## Kontributor

Terima kasih kepada seluruh anggota tim yang telah berkontribusi dalam pengembangan Transpara.

**Developed by Tim Transpara — Teknik Informatika, Fakultas Vokasi, Universitas Airlangga.**