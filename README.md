# Gosheer POS (Goravel)

Aplikasi web kasir (Point of Sale) untuk UMKM berbasis **Goravel (Go)** dengan arsitektur MVC, server-side rendering (`.tmpl`), MySQL, dan dashboard interaktif (Chart.js).

## Fitur Utama

- Login dan logout (tanpa register publik)
- Dashboard interaktif:
  - Transaksi hari ini
  - Pendapatan hari ini & total pendapatan
  - Produk terlaris
  - Kesehatan stok
  - Chart tren pendapatan 14 hari
  - Chart komposisi penjualan kategori
- Manajemen kategori (CRUD)
- Manajemen produk (CRUD + pagination)
- Transaksi penjualan:
  - Tambah ke keranjang
  - Hitung subtotal otomatis
  - Input bayar dan hitung kembalian
  - Simpan transaksi + detail transaksi
- Riwayat transaksi + detail
- Laporan periode tanggal
- Flash message dan validasi form

## Tech Stack

- Go + Goravel
- Gorm (ORM Goravel)
- MySQL
- HTML template `.tmpl`
- CSS custom clean modern
- Chart.js (CDN)

## Prasyarat

- Go (disarankan 1.22+)
- MySQL aktif (Laragon / XAMPP / local MySQL server)
- Database: `gosheer_db`

## Konfigurasi Environment

1. Salin file env:

```bash
copy .env.example .env
```

2. Pastikan isi `.env` minimal seperti berikut:

```env
APP_NAME=Gosheer
APP_ENV=local
APP_DEBUG=true
APP_HOST=127.0.0.1
APP_PORT=3000
APP_URL=http://localhost

SESSION_DRIVER=file
SESSION_LIFETIME=120

DB_CONNECTION=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_DATABASE=gosheer_db
DB_USERNAME=root
DB_PASSWORD=
```

## Setup dan Menjalankan Project

1. Install dependency:

```bash
go mod tidy
```

2. Buat database `gosheer_db` di phpMyAdmin/Laragon.

3. Jalankan migrasi + seeder:

```bash
go run . artisan migrate:fresh --seed
```

4. Jalankan aplikasi:

```bash
go run main.go
```

5. Akses di browser:

```text
http://127.0.0.1:3000
```

## Akun Default

- Email: `admin@gosheer.test`
- Password: `password`

## Command Berguna

- Migrasi:

```bash
go run . artisan migrate
```

- Seed ulang:

```bash
go run . artisan db:seed
```

- Test:

```bash
go test ./...
```

## Struktur Folder Inti

```text
app/
  http/controllers/
  http/middleware/
  models/
  services/
  support/
bootstrap/
config/
database/
  migrations/
  seeders/
public/
  css/
resources/
  views/
routes/
  web.go
main.go
```

## Troubleshooting

- Jika muncul `HTTP ERROR 500`, cek:
  - konfigurasi `.env` (terutama `DB_*` dan `SESSION_DRIVER`)
  - MySQL benar-benar aktif
  - migrasi sudah dijalankan
- Jika perubahan UI tidak terlihat, lakukan hard refresh browser (`Ctrl + F5`).
- Jika port `3000` sudah dipakai, hentikan proses lama lalu jalankan ulang `go run main.go`.

