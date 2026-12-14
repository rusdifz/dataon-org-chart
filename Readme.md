# DataOn Org Chart — Struktur Organisasi (Max 5 Level)

Aplikasi web dan API berbasis **Go (Golang)**, **Fiber v2**, **GORM**, dan **PostgreSQL** untuk mengelola struktur organisasi hierarkis hingga 5 level (*Recruitment Test — Backend Developer*).

## Fitur Utama

- **CRUD Struktur Organisasi**: Tambah (*Create*), tampilkan (*Read*), ubah (*Edit*), dan hapus (*Delete*) unit organisasi melalui halaman web maupun endpoint API.
- **Hierarki Maksimal 5 Level**:
  - Validasi batas kedalaman 1–5 level pada level aplikasi dan database (`CHECK (level BETWEEN 1 AND 5)`).
  - Pencegahan *circular reference* (unit tidak dapat dipindahkan ke dirinya sendiri atau keturunannya).
  - Pemindahan *parent* secara otomatis menghitung ulang level seluruh keturunan (*cascade level update*) dalam transaksi database.
  - Penghapusan unit turut menghapus seluruh unit di bawahnya (`ON DELETE CASCADE`).
- **Tree View Expand & Collapse**:
  - Setiap node bertingkat dapat di-*expand* / *collapse* secara individual maupun massal (*Expand All* / *Collapse All*).
  - Penyusunan *flat list* menjadi *tree* berjalan dalam kompleksitas $O(n)$.
- **Keamanan Endpoint (`X-Internal-Key`)**:
  - Seluruh endpoint `/org-charts` dilindungi `InternalKeyMiddleware` dengan konstanta `X-Internal-Key` (siap dikembangkan ke penyimpanan database).

## Tech Stack

- **Bahasa**: Go 1.26
- **Web Framework**: [Fiber v2](https://gofiber.io) + `gofiber/template/html/v2`
- **ORM & Database**: [GORM](https://gorm.io) + PostgreSQL (`gorm.io/driver/postgres`)
- **CLI & Migrasi**: [Cobra](https://github.com/spf13/cobra), [golang-migrate](https://github.com/golang-migrate/migrate), [godotenv](https://github.com/joho/godotenv)

## Struktur Proyek

```text
dataon-org-chart/
├── api/
│   └── index.go                         # Entrypoint Vercel Serverless Function (adaptor Fiber)
├── cmd/
│   ├── main.go                          # Entrypoint Cobra CLI & load .env
│   ├── serve.go                         # Bootstrap Fiber server lokal & graceful shutdown
│   ├── migrate.go                       # Subcommand migrasi SQL (up)
│   └── seed.go                          # Subcommand seed data awal 5 level
├── internal/
│   ├── controller/controller.go         # Handler HTML UI & API /org-charts + RegisterRoutes
│   ├── dto/dto.go                       # Request & response DTO
│   ├── model/model.go                   # Entitas GORM OrgChart (tabel org_charts)
│   ├── repository/repository.go         # Akses DB GORM, transaksi, CTE cycle & depth check
│   ├── server/app.go                    # Builder Fiber App bersama (lokal & Vercel)
│   └── service/service.go               # Validasi bisnis & buildTree O(n)
├── migrations/
│   ├── 20261214215041_org_charts.up.sql
│   └── 20261214215041_org_charts.down.sql
├── pkg/
│   ├── config/env.go                    # Helper APP_ENV
│   ├── driver/database/postgre/         # Koneksi, DSN builder, & connection pool GORM
│   ├── middleware/                      # CORS & InternalKeyMiddleware
│   ├── shared/constant/auth.go          # Konstanta HeaderInternalKey & InternalServiceKey
│   └── web/                             # Response envelope, error helper, validator
├── views/
│   ├── embed.go                         # Embed HTML template (go:embed)
│   └── index.html                       # Tampilan web CRUD & Tree View
├── Makefile
├── vercel.json                          # Konfigurasi routing & build Go di Vercel
└── go.mod
```

## Cara Menjalankan

### 1. Prasyarat
- **Go** `1.26+`
- **PostgreSQL** yang sudah berjalan dan siap diakses

### 2. Konfigurasi Environment
Buat file `.env` di root proyek (atau set environment variable secara langsung):

```env
APP_ENV=development
APP_PORT=8001

DB_HOST=localhost
DB_PORT=5432
DB_NAME=dataon
DB_USER=postgres
DB_PASS=postgres
DB_SSL=disable
```

> Aplikasi juga mendukung `DATABASE_URL` (diprioritaskan jika diset) serta `PORT` (diprioritaskan di atas `APP_PORT`, dengan default `3000`).

### 3. Install Dependencies, Migrasi, & Seed Data
```bash
# Unduh dependency Go
go mod tidy

# Jalankan migrasi tabel org_charts
make migrate
# atau: go run ./cmd migrate

# Isi data awal hierarki organisasi (5 level, aman dijalankan berulang)
make seed
# atau: go run ./cmd seed
```

### 4. Jalankan Server
```bash
make run
# atau: go run ./cmd serve
```

Buka browser dan akses:
- `http://localhost:8001` (atau sesuai `PORT` / `APP_PORT` yang dikonfigurasi)

Untuk build binary produksi:
```bash
make build
# menghasilkan binary di bin/org-chart
```

## Daftar Endpoint

| Method | Path | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/health` | Publik | Cek status server & koneksi database |
| `GET` | `/` | Publik | Halaman utama UI (Tree View + Form CRUD) |
| `GET` | `/org-charts` | `X-Internal-Key` | Ambil daftar unit dalam format `tree` & `flat` (JSON) |
| `POST` | `/org-charts` | `X-Internal-Key` | Tambah unit organisasi baru (JSON / Form) |
| `POST` | `/org-charts/:id/update` | `X-Internal-Key` | Perbarui unit & hitung ulang level turunan |
| `PUT` | `/org-charts/:id` | `X-Internal-Key` | Alias RESTful untuk update unit |
| `POST` | `/org-charts/:id/delete` | `X-Internal-Key` | Hapus unit beserta seluruh keturunannya |
| `DELETE` | `/org-charts/:id` | `X-Internal-Key` | Alias RESTful untuk hapus unit |

### Header Pengujian (Postman / cURL)

Seluruh endpoint di bawah `/org-charts` wajib menyertakan header berikut (nilai default didefinisikan di `pkg/shared/constant/auth.go`):

```text
X-Internal-Key: dataon-org-chart-internal-key
```

Contoh request membuat unit baru:

```bash
curl -X POST http://localhost:8001/org-charts \
  -H "Content-Type: application/json" \
  -H "X-Internal-Key: dataon-org-chart-internal-key" \
  -d '{
    "code": "DVS00020",
    "name": "Engineering Platform",
    "parent_id": 1
  }'
```

## Deploy ke Vercel (Auto-Deploy via GitHub)

Proyek ini sudah dilengkapi `api/index.go`, `vercel.json`, dan embedded HTML template (`views/embed.go`) agar bisa berjalan sebagai Go Serverless Function di Vercel:

1. **Jalankan migrasi & seed** ke database PostgreSQL cloud (mis. Aiven / Neon / Supabase) dari lokal terlebih dahulu:
   ```bash
   make migrate
   make seed
   ```
2. **Push repository ke GitHub** (pastikan `.env` tidak ikut ter-push; sudah di-ignore di `.gitignore`).
3. **Import repository di Vercel**:
   - Buka [Vercel Dashboard](https://vercel.com) → **Add New Project** → pilih repo GitHub.
   - Framework Preset biarkan **Other** (Vercel mendeteksi runtime Go otomatis dari `api/index.go` & `go.mod`).
   - Tambahkan **Environment Variables** di Project Settings Vercel:
     - `APP_ENV=production`
     - `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASS`, `DB_SSL=require` *(atau isi `DATABASE_URL`)*
   - Klik **Deploy**. Setelah terhubung, setiap `git push` ke GitHub akan otomatis men-deploy ulang ke Vercel.
