# CLAUDE.md

Panduan untuk Claude Code di proyek **Social Trend Finder**. Detail lengkap ada di `README.md` (sumber kebenaran untuk arsitektur dan roadmap). File ini merangkum hal yang harus selalu diikuti.

## Ringkasan

Aplikasi web untuk menemukan dan memantau tren keyword (fokus Indonesia). Monorepo:

- `backend/`: Go + Fiber v3 + GORM (driver pgx) + PostgreSQL (Supabase). Dua proses: `cmd/api` dan `cmd/worker`.
- `frontend/`: Nuxt (`ssr: false`) + Vue + TypeScript + Nuxt UI + Tailwind + Pinia + ECharts + Supabase JS.
- Auth: Supabase Auth. Backend memvalidasi JWT lewat JWKS.

## Status saat ini

- Sprint 1 selesai (fondasi, migration `profiles`, JWT middleware, `/api/v1/me`, frontend login + proxy).
- Sprint 2 (Core Backend), Sprint 3 (Spike Provider Data), dan Sprint 4 (Frontend Foundation) selesai; Google Trends alpha masih menunggu jawaban. Berikutnya: **Sprint 5 (Background Worker)**. Ikuti langkah di bagian Roadmap `README.md`, satu langkah per sesi.

## Perintah

Backend (jalankan dari `backend/`, karena `.env` dibaca dari folder kerja):

```bash
air                               # API di :8080 dengan live reload (go install github.com/air-verse/air@latest)
go run ./cmd/api                  # API di :8080
go run ./cmd/worker               # worker (setelah Sprint 5)
go test ./...
go vet ./...
migrate -path migrations -database "$DATABASE_URL_DIRECT" up
migrate -path migrations -database "$DATABASE_URL_DIRECT" down 1
migrate create -ext sql -dir migrations -seq <nama>
```

Frontend (dari `frontend/`):

```bash
npm run dev                       # :3000
npx nuxt prepare                  # regenerasi tipe
npm run build                     # nuxt build (server Nitro, bukan generate)
```

## Arsitektur backend

Layering wajib: `Handler -> Service -> Repository -> Database`.

- **Handler** (`internal/handler`): HTTP saja. Parse, validasi, panggil service, kirim response. Tanpa business logic dan tanpa akses DB.
- **Service** (`internal/service`): business logic. Bergantung pada **interface** repository agar mudah dimock.
- **Repository** (`internal/repository`): satu-satunya tempat query GORM.
- **Provider** (`internal/provider`): adapter sumber data eksternal di balik interface `TrendProvider`.
- **Middleware** (`internal/middleware`): auth, rate limit, dll.
- Semua route data berada di group `/api/v1` yang sudah dilindungi `auth.Require()`. Jangan menambah route data di luar group itu.

## Aturan keamanan (jangan dilanggar)

1. User ID **hanya** dari token (`c.Locals(middleware.CtxUserID)`). Jangan pernah dari body, query, atau path.
2. Setiap query data milik pengguna memfilter `WHERE user_id = ?` di repository. Akses by-ID ke data orang lain mengembalikan 404.
3. Jangan membaca, mencetak, atau menulis ulang isi `.env`/`.env.*` (kecuali `.env.example`). Jangan memasukkan secret ke kode, log, atau commit.
4. Jangan log header `Authorization`, token, atau password.
5. Service role/secret key Supabase tidak dipakai dan tidak boleh ada di frontend. Variabel frontend publik hanya `NUXT_PUBLIC_SUPABASE_URL` dan `NUXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`.
6. `NUXT_API_BASE` bersifat privat (tanpa prefix `PUBLIC`). Browser hanya memanggil `/api/v1/...` ke origin Nuxt; URL backend tidak boleh muncul di bundle atau tab Network.
7. Tidak ada scraping yang melanggar ToS. Sumber data: YouTube Data API, Wikipedia Pageviews API, dan Google Trends API alpha bila akses disetujui.

## Database

- Semua perubahan schema lewat migration (`backend/migrations`, golang-migrate), selalu dengan file `up` dan `down`. Jangan mengubah schema manual di dashboard Supabase.
- Setiap tabel baru di schema `public`: tulis `ALTER TABLE ... ENABLE ROW LEVEL SECURITY;` secara eksplisit. Akses data lewat Fiber (role `postgres`), bukan lewat Data API Supabase.
- Koneksi aplikasi lewat transaction pooler (port 6543) dengan `PreferSimpleProtocol: true`. Migration lewat session pooler (`DATABASE_URL_DIRECT`, port 5432).
- Tambahkan index untuk kolom yang sering difilter (`user_id`, `keyword_id`, `captured_at`).
- Daftar data memakai pagination dengan batas maksimum.

## Konvensi kode

**Go**
- Fiber **v3**: handler berbentuk `func(c fiber.Ctx) error` (Ctx adalah interface, bukan pointer). Banyak contoh online masih v2, cek dokumentasi v3 bila ragu.
- Error dibungkus dengan `fmt.Errorf("...: %w", err)`. Respons error seragam: `{"error":{"code":"...","message":"..."}}`. Jangan membocorkan detail internal ke klien.
- Logging dengan Zap (terstruktur). Teruskan `context.Context` ke semua panggilan I/O.
- Test table-driven untuk business logic. Provider diuji dengan HTTP client yang dimock (jangan memakai kuota API asli di test).
- Format dengan `gofmt`; jalankan `go vet ./...` sebelum commit.

**Frontend**
- Desain UI mengikuti `design.md` (warna, tipografi, komponen, layout, grafik, state, aksesibilitas). Baca sebelum membuat atau mengubah tampilan.
- TypeScript, Vue Composition API (`<script setup lang="ts">`).
- Panggilan API lewat composable `useApi` (menyertakan Bearer Token dan menangani 401). Jangan memanggil backend langsung.
- State global di Pinia (`app/stores`). Komponen UI memakai Nuxt UI.
- `server/api/v1/[...path].ts` hanya proxy; tidak ada business logic di `server/`.

## Alur kerja

- Satu langkah sprint per sesi. Kerjakan di branch pendek (`feat/...`), merge ke `main` setelah teruji.
- Commit kecil dengan prefiks `feat:`, `fix:`, `chore:`, `docs:`, `test:`.
- Jangan membuat fitur di luar sprint yang sedang dikerjakan. Ikuti batasan MVP (tanpa Redis, tanpa pembayaran, tanpa agent otonom).
- Sebelum menyatakan selesai: jalankan `go test ./...` (dan `go vet`), uji endpoint dengan curl, dan pastikan `git status` tidak memuat `.env` atau secret.
- Jika desain berubah, perbarui `README.md` (arsitektur, roadmap, risiko) di commit yang sama.
- Bila ada keputusan yang ambigu atau berdampak ke arsitektur, tanyakan dulu daripada menebak.

## Referensi cepat

- Endpoint awal: `/api/v1/me`, `/dashboard`, `/search`, `/search/:id`, `/keywords`, `/keywords/:id`, `/keywords/:id/history`, `/keywords/:id/related`, `/keywords/:id/analyze`, `/history`.
- Tabel inti: `profiles`, `keywords`, `platforms`, `search_jobs`, `search_histories`, `trend_snapshots`, `trend_metrics`, `related_keywords`, `ai_analyses`.
- Antrean job: tabel `search_jobs` dengan `SELECT ... FOR UPDATE SKIP LOCKED` (kolom `attempts`, `max_attempts`, `run_at`, `locked_at`, `last_error`).
- Kategori tren: Rising, Stable, Declining (aturan ambang ada di README, Sprint 6).