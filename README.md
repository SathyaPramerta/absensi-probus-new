# Absensi Probus v2

Migrasi sistem **Absensi Probus** ke arsitektur modular **Go (Gin + GORM + PostgreSQL)** dan **Vue 3 (Vite + Pinia + Vue Router + Tailwind CSS v4)**, mengadopsi pola arsitektur Layrd.

## Struktur Direktori

```text
absensi-probus-v2/
├── cmd/
│   ├── server/main.go          # Entrypoint HTTP server
│   └── migrate/main.go         # Entrypoint migrasi / seeder
├── internal/
│   ├── bootstrap/              # Wiring konfigurasi, route, DB, storage, modul
│   ├── buildinfo/              # Info versi build
│   └── modules/                # Modul domain aplikasi
│       └── auth/               # Login staf (Email + PIN) & admin (Email + Password)
├── pkg/
│   ├── config/                 # Loader .env (termasuk timezone Asia/Makassar & IP filter)
│   ├── core/                   # App container, lifecycle modul, graceful shutdown, SPA embed
│   ├── database/               # PostgreSQL DBManager & BaseRepository[T]
│   ├── logger/                 # File error logger dengan rotasi otomatis
│   ├── middleware/             # CORS, JWTAuth, IPFilter, RateLimit, Recovery, RequestID
│   ├── response/               # Envelope response JSON standar
│   └── utils/                  # Bcrypt, JWT, file uploader, timezone WITA
├── frontend/                   # Aplikasi Vue 3 SPA
│   ├── src/
│   │   ├── assets/
│   │   ├── layouts/
│   │   ├── router/
│   │   ├── services/
│   │   ├── stores/
│   │   └── views/
│   └── embed.go                # Embed frontend/dist saat SPA_ENABLED=true
└── storage/
    ├── logs/
    └── uploads/
```

## Cara Menjalankan (Development)

1. **Konfigurasi Environment**
   - Salin `.env.example` menjadi `.env` lalu sesuaikan konfigurasi PostgreSQL (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`).
2. **Jalankan Backend Go**
   ```bash
   go mod tidy
   go run ./cmd/server
   ```
   Server API berjalan di `http://localhost:8080/api/v1` (`GET /health`).
3. **Jalankan Frontend Vue**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```
   Frontend berjalan di `http://localhost:5173` dengan proxy otomatis `/api` dan `/storage` ke `http://localhost:8080`.

## Build Single Binary (Embedded SPA)

```bash
cd frontend
npm run build
cd ..
go run ./cmd/server
# Set SPA_ENABLED=true di .env
go build -o absensi-probus.exe ./cmd/server
```
