
# Transpara — Sistem Manajemen Kas dan Transparansi Keuangan Kelompok

Backend REST API menggunakan **Go (Golang)**, **MySQL/MariaDB**, **Clean Architecture**, **Background Job**, **Redis**, dan **Swagger**.

Transpara (*Transparent Group Financial Management System*) adalah sistem pengelolaan keuangan kelompok berbasis digital untuk meningkatkan transparansi, akuntabilitas, dan pengawasan atas seluruh aktivitas keuangan kelompok atau organisasi. Bendahara mengelola kas, sedangkan setiap anggota dapat memantau kondisi keuangan secara langsung.

---

## Anggota Tim dan Pembagian Modul

| Anggota | Peran | Modul |
|---------|-------|-------|
| Naisya Gina Azzahra (434241068) | Git Master | Modul Autentikasi & Keamanan (registrasi, verifikasi OTP, login, JWT) |
| Bunga Lala Sal Sabila (434241066) | Developer | Modul Transaksi Keuangan, Background Email Notification, dan In-App Notification |
| Naily Nugraheni (434241086) | Developer | Modul Anggaran dan Voting |

---

## Role pada Sistem

| Role | Hak akses utama |
|------|-----------------|
| Bendahara (Admin) | Mengelola data anggota, iuran, transaksi, anggaran, pengajuan pengeluaran, reimbursement, dan laporan |
| Anggota (User) | Melihat saldo dan riwayat transaksi, memantau iuran, mengunggah bukti pembayaran, mengajukan reimbursement, dan memberi persetujuan pengeluaran |

---

## Fitur Sistem

| No | Fitur | Role | Status |
|----|-------|------|--------|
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

## Rancangan Database

| Tabel | Kolom utama | Status |
|-------|-------------|--------|
| users | id, name, email, phone, password_hash, is_verified, role, created_at, updated_at | Ada (migrasi 001, 002, 007, 010) |
| otp_tokens | id, user_id, otp_hash, expires_at, is_used, attempt_count, created_at | Ada (migrasi 003) |
| login_attempts | id, email, attempts, blocked_until, last_attempt_at, created_at | Ada (migrasi 011) |
| token_blacklist | id, token, expired_at, created_at | Ada (migrasi 012) |
| budgets | pos anggaran: nama, batas dana, periode | Ada (migrasi 004) |
| expense_requests | pengajuan dana beserta status | Ada (migrasi 005) |
| expense_votes | suara setuju atau tolak per pengajuan | Ada (migrasi 006) |
| categories | id, name, type, created_at, updated_at | Ada (migrasi 008) |
| transactions | id, category_id, created_by, expense_request_id, type, amount, description, transaction_date, created_at, updated_at | Ada (migrasi 009) |
| refresh_tokens | token refresh pengguna | Ada (migrasi 013) |
| notifications | id, user_id, title, message, notification_type, related_id, is_read, created_at | Ada (migrasi 015) |

**Catatan:** Sistem ini melayani satu kelompok, sehingga tidak ada kolom `group_id`. Batasan `CHECK` pada migrasi 004, 005, dan 009 hanya dijalankan oleh MariaDB 10.2.1+ atau MySQL 8.0.16+.

---

## Struktur Proyek

```text
transpara-backend/
├── main.go
├── app/
│   ├── model/
│   │   └── notification.go
│   ├── repository/
│   │   └── notification_repository.go
│   └── service/
│       └── notification_service.go
├── config/
├── database/
│   ├── mysql.go
│   └── migrations/
│       ├── 001 - ...
│       ├── ...
│       ├── 013 - ...
│       └── 015_create_notifications_table.sql
├── helper/
│   ├── jwt.go
│   ├── email/
│   │   └── smtp.go
│   └── notification/
│       ├── task.go
│       └── worker.go
├── middleware/
│   ├── jwt_middleware.go
│   └── role_middleware.go
├── route/
│   └── notification_route.go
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

## Cara Menjalankan

### 1. Clone Repository

```bash
git clone <repository-url>
cd transpara-backend
```

### 2. Konfigurasi Environment

Salin `.env.example` menjadi `.env`, kemudian isi nilainya sesuai konfigurasi lokal.

```env
APP_PORT=8080
APP_NAME=Transpara API

DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASS=your_password_here
DB_NAME=transpara

JWT_SECRET=ganti_dengan_secret_yang_kuat_dan_panjang
JWT_ISSUER=transpara-api
JWT_EXPIRED_HOUR=24

# SMTP Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_gmail_app_password
SMTP_SENDER_NAME=Transpara

# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

**Catatan SMTP:**
- Gunakan Google App Password, bukan password login Gmail biasa.
- Akun Google harus mengaktifkan 2-Step Verification.
- App Password terdiri dari 16 karakter dan ditulis tanpa spasi.

**Catatan Redis:**
- Redis digunakan sebagai message broker untuk antrean background email.
- Pastikan Redis berjalan sebelum menjalankan backend.
- Jangan commit file `.env` yang berisi credential asli ke GitHub.

### 3. Persiapan Database

Buat database dengan nama `transpara`, kemudian jalankan seluruh file migrasi yang diperlukan secara berurutan dari folder `database/migrations/`.

Untuk migrasi notifikasi:

```sql
USE transpara;

SOURCE database/migrations/015_create_notifications_table.sql;
```

Migrasi tersebut membuat tabel `notifications` dengan foreign key ke `users(id)`.

### 4. Menjalankan Redis

Jika menggunakan Docker, jalankan:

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

Jika berhasil, Redis memberikan respons:

```text
PONG
```

### 5. Menjalankan Backend

Jalankan perintah:

```bash
go run main.go
```

Jika berhasil, backend berjalan pada:

```text
http://localhost:8080
```

Backend akan menjalankan API sekaligus background email worker.

---

## Dokumentasi API (Swagger)

Transpara menyediakan dokumentasi REST API menggunakan Swagger untuk mempermudah developer memahami dan menguji endpoint backend.

**URL Swagger:**

```text
http://localhost:8080/swagger/index.html
```

Dokumentasi mencakup modul:
- Autentikasi dan keamanan.
- Manajemen anggaran.
- Pengajuan dana dan voting.
- Manajemen kategori.
- Transaksi keuangan.
- In-App Notification.

### Cara Menggunakan Swagger

1. Jalankan backend menggunakan `go run main.go`.
2. Buka halaman Swagger melalui browser.
3. Pilih endpoint yang ingin diuji.
4. Klik **Try it out**.
5. Untuk endpoint yang membutuhkan autentikasi, klik **Authorize**.
6. Masukkan JWT dengan format:

```text
Bearer <token>
```

7. Isi parameter atau request body sesuai kebutuhan.
8. Klik **Execute** untuk menjalankan request.

---

## Modul Autentikasi dan Keamanan

Modul autentikasi bertanggung jawab atas registrasi pengguna, verifikasi OTP, login, dan pengelolaan akses menggunakan JWT.

### Endpoint

| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| POST | `/api/v1/auth/register` | Publik | Daftar akun baru dan kirim OTP ke email |
| POST | `/api/v1/auth/verify-otp` | Publik | Verifikasi akun dengan kode OTP |
| POST | `/api/v1/auth/resend-otp` | Publik | Kirim ulang kode OTP |
| POST | `/api/v1/auth/login` | Publik | Login dan mendapatkan token JWT |
| POST | `/api/v1/auth/forgot-password` | Publik | Meminta OTP untuk reset password |
| POST | `/api/v1/auth/reset-password` | Publik | Mengatur password baru |
| POST | `/api/v1/auth/logout` | Login | Logout dan invalidasi token |
| POST | `/api/v1/auth/refresh` | Sesuai implementasi | Memperbarui access token |
| GET | `/api/v1/auth/me` | Login | Data pengguna berdasarkan token |
| GET | `/api/v1/auth/profile` | Login | Melihat profil pengguna |
| PUT | `/api/v1/auth/profile` | Login | Memperbarui nama dan nomor telepon |
| PUT | `/api/v1/auth/change-password` | Login | Mengubah password dengan verifikasi password lama |

Setelah login, kirim token pada setiap request terlindungi dengan header:

```text
Authorization: Bearer <token>
```

### Fitur Keamanan

- **OTP:** 6 digit, dibuat dengan `crypto/rand`, disimpan sebagai bcrypt hash, berlaku 5 menit, dan hangus setelah 5 kali salah.
- **Rate limiting login:** akun diblokir 15 menit setelah 5 kali gagal login berturut-turut.
- **Token blacklist:** token yang sudah logout disimpan di database sehingga tidak bisa dipakai lagi meskipun belum kedaluwarsa.
- **Refresh token:** mengelola pembaruan access token.
- **Notifikasi email:** email sambutan dikirim setelah verifikasi berhasil dan notifikasi login dikirim ketika pengguna login, sesuai implementasi service.

### Contoh Request

**Register (`POST /api/v1/auth/register`):**

```json
{
  "name": "Naisya",
  "email": "naisya@gmail.com",
  "password": "password123"
}
```

**Login (`POST /api/v1/auth/login`):**

```json
{
  "email": "naisya@gmail.com",
  "password": "password123"
}
```

**Update profil (`PUT /api/v1/auth/profile`):**

```json
{
  "name": "Naisya Gina",
  "phone": "08123456789"
}
```

**Ganti password (`PUT /api/v1/auth/change-password`):**

```json
{
  "old_password": "password123",
  "new_password": "passwordbaru123"
}
```

### Kode Response

| Kode | Arti |
|------|------|
| 200 | Request berhasil |
| 201 | Registrasi berhasil |
| 400 | Input tidak valid atau OTP salah |
| 401 | Token tidak ada atau tidak valid |
| 429 | Terlalu banyak percobaan login gagal |

---

## Modul Anggaran dan Voting

Bendahara membuat pos anggaran, anggota mengajukan penggunaan dana, lalu seluruh anggota memberikan suara. Pengajuan yang disetujui mayoritas baru boleh dicairkan oleh modul transaksi.

### Persiapan Database

Migrasi modul ini ada di `database/migrations/004` sampai `database/migrations/007`.

```sql
USE transpara;

SOURCE database/migrations/004_create_budgets_table.sql;
SOURCE database/migrations/005_create_expense_requests_table.sql;
SOURCE database/migrations/006_create_expense_votes_table.sql;
SOURCE database/migrations/007_add_role_to_users.sql;
```

`SOURCE` hanya dikenali MySQL CLI. Di MySQL Workbench, buka dan jalankan setiap berkas melalui File > Open SQL Script.

Setiap user baru otomatis memiliki role `anggota`. Role `bendahara` dapat disetel melalui database:

```sql
UPDATE users
SET role = 'bendahara'
WHERE email = 'email_bendahara@contoh.com';
```

Perubahan role langsung berlaku tanpa login ulang karena role dibaca dari database pada setiap request.

### Endpoint

Semua endpoint wajib menggunakan header `Authorization: Bearer <token>`.

| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| GET | `/api/v1/budgets` | Login | Daftar pos anggaran beserta sisa dana |
| GET | `/api/v1/budgets/:id` | Login | Detail satu pos anggaran |
| POST | `/api/v1/budgets` | Bendahara | Membuat pos anggaran |
| PUT | `/api/v1/budgets/:id` | Bendahara | Mengubah pos anggaran |
| GET | `/api/v1/expense-requests` | Login | Daftar pengajuan |
| GET | `/api/v1/expense-requests/:id` | Login | Detail pengajuan beserta hitungan suara |
| POST | `/api/v1/expense-requests` | Login | Membuat pengajuan dana |
| POST | `/api/v1/expense-requests/:id/vote` | Login | Memberikan suara setuju atau tolak |

Filter daftar pengajuan:

```text
?status=pending
?status=approved
?status=rejected
```

### Contoh Request

**Membuat pos anggaran**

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

**Membuat pengajuan dana**

`POST /api/v1/expense-requests`

```json
{
  "budget_id": 1,
  "title": "Beli konsumsi",
  "amount": 500000,
  "reason": "Konsumsi untuk peserta kegiatan"
}
```

**Memberikan suara**

`POST /api/v1/expense-requests/:id/vote`

Nilai `vote` adalah `yes` atau `no`.

```json
{
  "vote": "yes"
}
```

Format response menggunakan `success`, `message`, dan `data` (hanya saat sukses).

### Aturan Bisnis

- Hanya bendahara yang boleh membuat dan mengubah pos anggaran.
- Pos anggaran harus tersedia dan tanggal hari ini harus berada dalam periode pos anggaran.
- Nominal pengajuan tidak boleh melebihi sisa dana.
- Status awal pengajuan adalah `pending`.
- Sisa dana dihitung dari `max_amount` dikurangi total pengajuan berstatus `pending` dan `approved`.
- Pengajuan berstatus `rejected` tidak dihitung dalam penggunaan anggaran.
- Total anggota voting adalah seluruh user dengan `is_verified = 1`, termasuk bendahara.
- Pengajuan disetujui (`approved`) apabila suara setuju melewati 50% total anggota.
- Pengajuan ditolak (`rejected`) apabila suara tolak mencapai 50% total anggota sehingga suara setuju tidak mungkin melewati 50% lagi.
- Saat status berubah menjadi `approved` atau `rejected`, kolom `decided_at` otomatis terisi.
- Satu user hanya boleh memberikan satu suara untuk setiap pengajuan.
- Voting hanya dapat dilakukan ketika status masih `pending`.
- Proses voting menggunakan database transaction dan penguncian baris untuk menjaga akurasi hitungan ketika beberapa anggota memberikan suara secara bersamaan.
- Pos anggaran tidak dapat diubah menjadi `max_amount` yang lebih kecil dari dana yang sudah diajukan.

### Kode Response

| Kode | Arti |
|------|------|
| 400 | Input tidak valid |
| 401 | Token tidak ada atau tidak valid |
| 403 | Role tidak memiliki akses |
| 404 | Pos anggaran atau pengajuan tidak ditemukan |
| 409 | Sudah melakukan voting atau voting sudah ditutup |
| 422 | Aturan bisnis tidak terpenuhi |

### Penghubung ke Modul Transaksi

Pencairan dana hanya boleh dilakukan dari pengajuan berstatus `approved`.

Modul transaksi memanggil:

```go
ExpenseService.EnsureApproved(id)
```

Fungsi ini mengembalikan `model.ErrRequestNotApproved` jika status masih `pending` atau `rejected`, dan `model.ErrExpenseNotFound` jika ID tidak ditemukan.

### Pengujian Manual

Koleksi Postman tersedia di:

```text
docs/postman/transpara-anggaran-voting.postman_collection.json
```

Siapkan tepat empat akun terverifikasi (satu bendahara dan tiga anggota) sebelum menjalankan skenario pengujian.

---

## Modul Transaksi Keuangan

Bendahara mencatat pemasukan dan pengeluaran kas, sedangkan seluruh anggota dapat melihat riwayat transaksi dan saldo.

Pengeluaran wajib terhubung ke pengajuan dana berstatus `approved` dari modul anggaran, sehingga uang hanya keluar setelah disetujui anggota.

### Persiapan Database

Migrasi modul ini ada di `database/migrations/008` dan `database/migrations/009`.

```sql
USE transpara;

SOURCE database/migrations/008_create_categories_table.sql;
SOURCE database/migrations/009_create_transactions_table.sql;
```

Migrasi 008 sekaligus mengisi tujuh kategori awal.

| Tipe | Kategori Awal |
|------|---------------|
| income | Iuran Anggota, Donasi, Lain-lain |
| expense | Konsumsi, Perlengkapan, Kegiatan, Lain-lain |

### Endpoint

Semua endpoint wajib menggunakan header `Authorization: Bearer <token>`.

| Method | Endpoint | Akses | Deskripsi |
|--------|----------|-------|-----------|
| GET | `/api/v1/categories` | Login | Daftar kategori |
| POST | `/api/v1/categories` | Bendahara | Membuat kategori |
| GET | `/api/v1/transactions` | Login | Daftar transaksi terbaru |
| GET | `/api/v1/transactions/summary` | Login | Ringkasan pemasukan, pengeluaran, dan saldo |
| GET | `/api/v1/transactions/:id` | Login | Detail transaksi |
| POST | `/api/v1/transactions` | Bendahara | Mencatat pemasukan atau pengeluaran |

Filter `GET /api/v1/categories`:

```text
?type=income
?type=expense
```

Filter `GET /api/v1/transactions`:

| Parameter | Nilai | Keterangan |
|-----------|-------|------------|
| type | income atau expense | Filter tipe transaksi |
| category_id | Angka | Filter kategori |
| from | YYYY-MM-DD | Tanggal awal, ikut dihitung |
| to | YYYY-MM-DD | Tanggal akhir, ikut dihitung |

### Contoh Request

**Membuat kategori**

`POST /api/v1/categories`

```json
{
  "name": "Sponsor",
  "type": "income"
}
```

**Mencatat pemasukan**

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

**Mencatat pengeluaran dari pengajuan yang disetujui**

```json
{
  "type": "expense",
  "category_id": 4,
  "expense_request_id": 1,
  "description": "Konsumsi kegiatan",
  "transaction_date": "2026-11-15"
}
```

Nominal pengeluaran diambil dari pengajuan, bukan dari input request.

**Contoh data ringkasan saldo**

`GET /api/v1/transactions/summary`

```json
{
  "total_income": 2000000,
  "total_expense": 500000,
  "balance": 1500000
}
```

Format response menggunakan `success`, `message`, dan `data` (hanya saat sukses).

### Aturan Bisnis

- Hanya bendahara yang boleh membuat kategori dan mencatat transaksi.
- Anggota biasa hanya dapat melihat kategori, daftar transaksi, dan saldo.
- Kategori harus tersedia dan tipenya harus sama dengan tipe transaksi.
- Pasangan nama dan tipe kategori bersifat unik tanpa membedakan huruf besar dan kecil.
- Nama kategori yang sama boleh digunakan pada tipe berbeda.
- Pemasukan (`income`) wajib memiliki `amount` lebih dari 0 dan tidak boleh menyertakan `expense_request_id`.
- Pengeluaran (`expense`) wajib memiliki `expense_request_id`.
- Pengajuan pengeluaran harus berstatus `approved`.
- Nominal pengeluaran diambil dari pengajuan, bukan dari input request.
- Satu pengajuan hanya dapat dicairkan satu kali. Aturan ini dijaga menggunakan `UNIQUE KEY` di database.
- `transaction_date` menggunakan format `YYYY-MM-DD`.
- Saldo kas dihitung dari total pemasukan dikurangi total pengeluaran.
- Pencairan saat ini hanya dibatasi status `approved` dan sisa dana pos anggaran. Saldo kas tidak diperiksa, sehingga saldo dapat bernilai negatif jika pemasukan belum dicatat.

### Kode Response

| Kode | Arti |
|------|------|
| 400 | Input tidak valid |
| 401 | Token tidak ada atau tidak valid |
| 403 | Role tidak memiliki akses |
| 404 | Kategori, transaksi, atau pengajuan tidak ditemukan |
| 409 | Pengajuan sudah dicairkan atau kategori duplikat |
| 422 | Aturan bisnis tidak terpenuhi |

### Pengujian Manual

Koleksi Postman tersedia di:

```text
docs/postman/transpara-transaksi.postman_collection.json
```

Siapkan tepat empat akun terverifikasi (satu bendahara dan tiga anggota).

Urutan skenario:

1. Membuat kategori.
2. Mencatat pemasukan.
3. Membuat pos anggaran.
4. Membuat pengajuan dana.
5. Melakukan voting sampai status `approved`.
6. Mencairkan dana melalui transaksi.
7. Memeriksa saldo kas.

---

## Modul Notifikasi

Transpara menyediakan dua jenis notifikasi, yaitu **Background Email Notification** dan **In-App Notification**. Keduanya memiliki fungsi berbeda tetapi dapat digunakan untuk menyampaikan informasi aktivitas keuangan kepada anggota.

### 1. Background Email Notification

Sistem menggunakan Asynq dan Redis untuk mengirimkan informasi aktivitas keuangan melalui email secara asynchronous sehingga proses pengiriman tidak menghambat proses utama API.

#### Teknologi yang Digunakan

| Teknologi | Fungsi |
|-----------|--------|
| Asynq | Mengelola task dan antrean pekerjaan secara asynchronous |
| Redis | Menyimpan antrean task email |
| Gmail SMTP | Mengirim email kepada anggota |
| Background Worker | Mengambil task dari antrean dan memproses pengiriman email |

#### Jenis Notifikasi Email

| No | Aktivitas | Penerima | Keterangan |
|----|-----------|-----------|------------|
| 1 | Pengajuan dana baru | Anggota terverifikasi | Informasi pengajuan dana yang menunggu voting |
| 2 | Hasil voting | Anggota terverifikasi | Informasi pengajuan yang disetujui atau ditolak |
| 3 | Transaksi baru | Anggota terverifikasi | Informasi transaksi keuangan baru |

#### Alur Pengiriman Email

1. User melakukan aktivitas melalui API.
2. Service menjalankan logika bisnis dan menyimpan data ke database.
3. Service membuat email notification task.
4. Task dimasukkan ke antrean Redis menggunakan Asynq.
5. Background Worker mengambil task dari antrean.
6. Worker memanggil layanan SMTP untuk mengirim email.
7. Jika pengiriman gagal, Asynq dapat melakukan percobaan ulang sesuai konfigurasi retry.

#### Komponen Implementasi

| Komponen | Lokasi | Fungsi |
|----------|--------|--------|
| Email Task | `helper/notification/task.go` | Membuat task dan memasukkannya ke antrean Redis |
| Email Worker | `helper/notification/worker.go` | Memproses task dan mengirim email |
| Email Service | `helper/email/smtp.go` | Mengirim email melalui Gmail SMTP |
| Expense Service | `app/service/expense_service.go` | Memicu notifikasi pengajuan dana dan hasil voting |
| Transaction Service | `app/service/transaction_service.go` | Memicu notifikasi transaksi baru |

#### Mekanisme Pengiriman

- Notifikasi email ditujukan kepada anggota dengan email terverifikasi.
- Task email dimasukkan ke antrean menggunakan `notification.EnqueueEmail()`.
- Worker memproses task dengan memanggil layanan pengiriman email.
- Asynq menggunakan konfigurasi maksimal lima kali percobaan ulang (`MaxRetry(5)`).
- Jika Redis atau SMTP mengalami masalah, error dicatat melalui log.
- Pengiriman email dilakukan secara internal oleh service, bukan melalui endpoint khusus untuk mengirim email.

#### Menjalankan Background Worker

Background worker dijalankan otomatis ketika backend dijalankan:

```bash
go run main.go
```

Contoh log:

```text
[WORKER] Memulai email notification worker...
```

Redis dan konfigurasi SMTP harus tersedia agar pengiriman email dapat berjalan.

### 2. In-App Notification

In-App Notification merupakan fitur notifikasi yang disimpan langsung ke database sehingga pengguna dapat melihat daftar pemberitahuan melalui endpoint API tanpa harus membuka email.

Notifikasi memiliki informasi judul, pesan, jenis notifikasi, ID data terkait, status dibaca, dan waktu pembuatan.

#### Teknologi yang Digunakan

| Teknologi | Fungsi |
|-----------|--------|
| Go | Mengimplementasikan logika notifikasi |
| Fiber v2 | Menyediakan REST API |
| MySQL/MariaDB | Menyimpan data notifikasi |
| JWT | Membatasi akses notifikasi berdasarkan pengguna yang login |
| Swagger | Dokumentasi dan pengujian endpoint |

#### Struktur Data Notifikasi

| Kolom | Tipe | Keterangan |
|-------|------|------------|
| id | BIGINT UNSIGNED | ID notifikasi |
| user_id | BIGINT UNSIGNED | ID pengguna penerima |
| title | VARCHAR(255) | Judul notifikasi |
| message | TEXT | Isi notifikasi |
| notification_type | VARCHAR(50) | Jenis notifikasi |
| related_id | BIGINT UNSIGNED | ID data terkait, jika ada |
| is_read | BOOLEAN | Status sudah dibaca atau belum |
| created_at | TIMESTAMP | Waktu notifikasi dibuat |

#### Endpoint In-App Notification

Semua endpoint memerlukan autentikasi JWT.

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| GET | `/api/v1/notifications` | Mengambil seluruh notifikasi milik pengguna yang sedang login |
| GET | `/api/v1/notifications/unread-count` | Menghitung jumlah notifikasi yang belum dibaca |
| PATCH | `/api/v1/notifications/:id/read` | Menandai satu notifikasi sebagai sudah dibaca |
| PATCH | `/api/v1/notifications/read-all` | Menandai seluruh notifikasi pengguna sebagai sudah dibaca |

#### Komponen Implementasi

| Komponen | Lokasi | Fungsi |
|----------|--------|--------|
| Notification Model | `app/model/notification.go` | Mendefinisikan struktur data dan kontrak repository |
| Notification Repository | `app/repository/notification_repository.go` | Menangani operasi database notifikasi |
| Notification Service | `app/service/notification_service.go` | Menangani validasi dan logika bisnis notifikasi |
| Notification Route | `route/notification_route.go` | Menyediakan endpoint notifikasi |
| Notification Migration | `database/migrations/015_create_notifications_table.sql` | Membuat tabel notifikasi |

#### Mekanisme In-App Notification

1. Sistem menyediakan data notifikasi melalui service.
2. Data notifikasi disimpan dalam tabel `notifications`.
3. Pengguna melakukan request dengan JWT.
4. Sistem mengambil notifikasi berdasarkan ID pengguna dari token.
5. Pengguna dapat melihat daftar notifikasi dan jumlah yang belum dibaca.
6. Pengguna dapat menandai satu atau seluruh notifikasi sebagai sudah dibaca.

Setiap pengguna hanya dapat mengakses dan mengubah notifikasi miliknya sendiri.

#### Pengujian melalui Swagger

1. Jalankan backend dengan `go run main.go`.
2. Buka `http://localhost:8080/swagger/index.html`.
3. Login menggunakan akun yang sudah terverifikasi.
4. Klik **Authorize** dan masukkan JWT.
5. Buka bagian **Notifications**.
6. Uji endpoint daftar notifikasi.
7. Uji endpoint jumlah notifikasi belum dibaca.
8. Uji endpoint menandai notifikasi sebagai sudah dibaca.

**Catatan:** Endpoint notifikasi sudah tersedia dan terhubung dengan database. Pembuatan notifikasi otomatis dari aktivitas pengajuan dana, hasil voting, dan transaksi perlu diintegrasikan pada service terkait agar notifikasi muncul berdasarkan aktivitas tersebut.

---

## Teknologi yang Digunakan

- **Go (Golang)** — bahasa pemrograman utama.
- **Fiber v2** — HTTP framework REST API.
- **MySQL / MariaDB** — database relasional.
- **godotenv** — membaca konfigurasi `.env`.
- **bcrypt** — hashing password dan OTP.
- **golang-jwt** — autentikasi menggunakan JWT.
- **go-playground/validator** — validasi input request.
- **SMTP (Gmail)** — pengiriman email OTP dan notifikasi.
- **Asynq** — pengelolaan background task dan antrean email.
- **Redis** — penyimpanan antrean background notification.
- **Swagger** — dokumentasi dan pengujian REST API.

---

## Alur Kerja Tim (Git)

Setiap anggota bekerja pada branch masing-masing, misalnya:

```text
feat/transaksikeuangan-domain
feat/swagger-documentation
feat/background-notification
feat/in-app-notification
fitur-anggaran-voting
```

Ketentuan kerja Git:

1. Setiap anggota bekerja pada branch sesuai modul.
2. Buat commit kecil dengan pesan yang jelas, misalnya:

```bash
git commit -m "feat(domain): add Transaction entity"
```

3. Push branch ke repository GitHub.
4. Buat Pull Request menuju branch `main`.
5. Git Master melakukan review dan merge Pull Request.
6. Gunakan opsi **Create a merge commit** sesuai alur kerja tim.
7. File `.env` asli tidak boleh di-commit.

---

## Kontributor

Terima kasih kepada seluruh anggota tim yang telah berkontribusi dalam pengembangan Transpara.