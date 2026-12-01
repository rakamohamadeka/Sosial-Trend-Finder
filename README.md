# Social Trend Finder

Aplikasi web untuk menemukan, memantau, dan menganalisis tren berdasarkan keyword, dengan fokus pada tren di Indonesia.

Pengguna dapat memasukkan keyword, mengambil data tren dari beberapa platform, melihat perubahan popularitas dari waktu ke waktu, menemukan keyword terkait, serta mendapatkan analisis dan ide konten berbantuan AI.

Proyek personal yang dikembangkan bertahap (MVP terlebih dahulu) dengan teknologi open-source dan layanan gratis semaksimal mungkin.

## Daftar Isi

1. [Tujuan](#1-tujuan)
2. [Target Pengguna](#2-target-pengguna)
3. [Teknologi](#3-teknologi)
4. [Arsitektur](#4-arsitektur)
5. [Fitur](#5-fitur)
6. [Sumber Data](#6-sumber-data)
7. [Database](#7-database)
8. [Authentication dan Security](#8-authentication-dan-security)
9. [Background Worker](#9-background-worker)
10. [REST API](#10-rest-api)
11. [Struktur Folder](#11-struktur-folder)
12. [Menjalankan Secara Lokal](#12-menjalankan-secara-lokal)
13. [Environment Variables](#13-environment-variables)
14. [Deployment](#14-deployment)
15. [Roadmap](#15-roadmap)
16. [Prinsip Pengembangan](#16-prinsip-pengembangan)
17. [Batasan MVP](#17-batasan-mvp)
18. [Definition of Done](#18-definition-of-done)
19. [Risiko dan Keputusan Terbuka](#19-risiko-dan-keputusan-terbuka)

## 1. Tujuan

- Menemukan tren berdasarkan keyword.
- Mengumpulkan data tren dari beberapa platform.
- Memantau perubahan popularitas keyword.
- Menampilkan grafik dan statistik tren.
- Menemukan keyword yang berkaitan.
- Menghasilkan analisis tren dan ide konten menggunakan AI.
- Menyimpan riwayat pencarian dan hasil analisis.

## 2. Target Pengguna

- Content creator.
- Digital marketer.
- Blogger dan publisher.
- Pemilik bisnis online.
- Siapa pun yang melakukan riset topik atau keyword.

## 3. Teknologi

### Frontend

| Teknologi | Fungsi |
|---|---|
| Nuxt + Vue.js | Framework frontend |
| TypeScript | Type safety |
| Nuxt UI + Tailwind CSS | Komponen dan styling |
| Pinia | State management |
| ECharts | Grafik dan visualisasi |
| Supabase JS | Integrasi Supabase Auth |

### Backend

| Teknologi | Fungsi |
|---|---|
| Golang | Bahasa backend |
| Fiber v3 | HTTP framework dan REST API |
| GORM | ORM |
| pgx | PostgreSQL driver |
| PostgreSQL | Database utama |
| Zap | Structured logging |
| Cron | Penjadwalan pekerjaan berkala |

### Infrastruktur dan Layanan Eksternal

| Teknologi | Fungsi |
|---|---|
| Supabase Free | Managed PostgreSQL dan Authentication |
| OpenAI API | Analisis tren dan ide konten (tahap lanjutan) |
| Redis | Ditunda sampai benar-benar dibutuhkan |

> **Catatan:** Supabase hanya dipakai sebagai database dan authentication, bukan tempat menjalankan aplikasi Go. Backend Fiber dan worker dijalankan/di-deploy secara terpisah.

### Catatan Teknis Penting

- **Nuxt server proxy:** Gunakan `NUXT_API_BASE` (tanpa prefix `PUBLIC`) agar URL backend tidak ikut terkirim ke browser.
- **Fiber v3:** API-nya berbeda dari v2 dan banyak contoh online masih v2. Verifikasi status rilis stabil dan rujuk dokumentasi resmi v3.
- **Supabase + pgx/GORM:** Gunakan connection pooler Supabase. Pada mode *transaction* (port 6543), prepared statement tidak didukung, sehingga pgx harus dikonfigurasi memakai simple protocol. Alternatifnya, gunakan mode *session* atau koneksi langsung. Jalankan migration lewat koneksi langsung/session, bukan lewat transaction pooler.

## 4. Arsitektur

Alur utama:

1. Pengguna membuka aplikasi Nuxt dan login lewat Supabase Auth.
2. Frontend mendapatkan access token dari Supabase.
3. Frontend memanggil path relatif `/api/v1/...` ke server Nuxt dengan Bearer Token. URL backend tidak pernah terlihat di browser.
4. Server Nuxt (Nitro) meneruskan request ke backend Fiber sebagai proxy.
5. Fiber memvalidasi JWT menggunakan Supabase JWKS.
6. Request diproses melalui Service dan Repository ke Supabase PostgreSQL.
7. Pencarian dibuat sebagai job; worker mengambil data dari provider eksternal.
8. Hasil disimpan sebagai snapshot dan ditampilkan kembali oleh frontend.

### Proxy Nuxt ke Fiber

Browser hanya berkomunikasi dengan origin Nuxt. Server Nuxt meneruskan request (termasuk header `Authorization`) ke Fiber memakai URL backend yang disimpan sebagai runtime config privat.

```ts
// nuxt.config.ts
export default defineNuxtConfig({
  runtimeConfig: {
    apiBase: '', // dari env NUXT_API_BASE, hanya terbaca di server
  },
})
```

```ts
// server/api/v1/[...path].ts
export default defineEventHandler((event) => {
  const { apiBase } = useRuntimeConfig(event)
  const path = getRouterParam(event, 'path')
  const search = getRequestURL(event).search
  return proxyRequest(event, `${apiBase}/api/v1/${path}${search}`)
})
```

> **Catatan:** Proxy menyembunyikan URL backend, bukan menggantikan keamanan. Fiber tetap wajib memvalidasi JWT. Supabase Auth tetap dipanggil langsung dari browser (normal; anon key memang publik). Pendekatan ini membutuhkan frontend yang di-deploy sebagai server Nitro (`nuxt build`), bukan static (`nuxt generate`). Aplikasi memakai `ssr: false` (halaman dirender di browser karena sesi Supabase ada di browser), tetapi folder `server/` tetap berjalan sebagai server.

### Layering Backend

`Handler → Service → Repository → Database`

- **Handler:** menerima HTTP request dan mengembalikan response.
- **Service:** business logic.
- **Repository:** operasi database.
- **Model:** struktur data.
- **Middleware:** authentication, authorization, rate limiting, dan kebutuhan lintas endpoint.
- **Provider:** adapter ke sumber data eksternal, di balik interface.

## 5. Fitur

### 5.1 Dashboard

Keyword populer, tren terbaru, keyword yang naik, aktivitas pencarian, dan ringkasan analisis AI.

### 5.2 Keyword Search

Memasukkan keyword, memilih platform, menentukan rentang waktu, menjalankan pencarian, dan melihat hasil.

### 5.3 Trend Monitoring

Menyimpan snapshot data keyword agar perubahan popularitas dapat dipantau: popularitas, perubahan, grafik historis, waktu pengambilan, dan sumber data.

### 5.4 Related Keywords

Menampilkan keyword terkait dari provider. Jika provider tidak menyediakannya, gunakan fallback. Fallback MVP: artikel `id.wikipedia` yang isinya mirip (pencarian `morelike`), ditampilkan sebagai "topik terkait", bukan frasa pencarian; saran AI bisa menyusul di tahap lanjutan. Judul video YouTube tidak dipakai (lihat [Risiko](#19-risiko-dan-keputusan-terbuka)).

### 5.5 Analytics

Analisis berdasarkan popularitas, perubahan dalam periode tertentu, arah tren, dan perbandingan antar-keyword. Kategori awal: **Rising**, **Stable**, **Declining**.

> **Catatan metodologi:** Nilai tiap sumber punya makna berbeda dan tidak boleh dicampur dalam satu grafik tanpa label sumber. Jumlah kunjungan Wikipedia adalah angka absolut (bisa dibandingkan antar-periode), sedangkan Google Trends di situs web bersifat relatif (skala 0–100) per permintaan; Trends API alpha memakai skala yang konsisten antar-request, tetapi tetap bukan volume pencarian absolut. Bandingkan hanya data dari sumber dan query yang sama. Simpan nilai mentah beserta parameter query (keyword, region, rentang waktu) di snapshot, dan hitung kategori tren dengan aturan yang jelas (misalnya ambang persentase perubahan antar-periode).

### 5.6 AI Trend Analysis (tahap lanjutan)

Merangkum tren, menjelaskan kemungkinan alasan sebuah keyword populer, memberi insight, ide konten, dan rekomendasi keyword terkait. Diaktifkan setelah pengumpulan data stabil. Hasil di-cache dan dibatasi per pengguna untuk mengontrol biaya.

### 5.7 Search History

Menyimpan riwayat pencarian dan hasil analisis agar dapat dilihat kembali.

## 6. Sumber Data

| Platform | Kegunaan | Catatan |
|---|---|---|
| YouTube Data API | Tren dan pencarian video | Resmi dan gratis. Sejak 1 Juni 2026, `search.list` punya kuota sendiri: 100 panggilan/hari (tiap halaman tambahan dihitung). `videos.list` 1 unit dari kuota umum 10.000 unit/hari. **Provider pertama.** |
| Wikipedia Pageviews API | Time series minat per topik/artikel (`id.wikipedia`), daftar artikel terpopuler harian | Resmi, gratis, tanpa API key, data CC0. Wajib User-Agent deskriptif dengan kontak. Batas 200 request/menit dengan User-Agent patuh (10 tanpa identitas), dikirim satu per satu; ikuti `Retry-After`. Batas ini baru di 2026 dan bisa berubah. Hanya mencakup topik yang punya artikel Wikipedia. **Provider kedua.** |
| Google Trends API (alpha) | Minat pencarian dengan skala konsisten antar-request | Resmi tetapi alpha dan hanya untuk penguji yang disetujui (perlu mengajukan lewat formulir Google). Ditambahkan **hanya jika** akses disetujui. Jangan memakai pustaka scraping tidak resmi. |

**Keputusan sumber data (gratis):** MVP memakai YouTube dan Wikipedia Pageviews. Ajukan akses Google Trends API alpha secara paralel; karena memakai provider interface, provider baru bisa ditambahkan tanpa mengubah business logic. Definition of Done ("minimal satu provider") sudah terpenuhi oleh dua sumber pertama.

Integrasi memakai provider interface agar sumber dapat ditambah atau diganti tanpa mengubah business logic. Hindari scraping yang melanggar ketentuan layanan. Untuk menghemat kuota: cache hasil, deduplikasi snapshot, dan batasi pencarian terjadwal.

Contoh bentuk interface:

```go
type TrendProvider interface {
    Name() string
    FetchTrend(ctx context.Context, q TrendQuery) (*TrendResult, error)
    FetchRelated(ctx context.Context, q TrendQuery) ([]RelatedKeyword, error)
}
```

## 7. Database

PostgreSQL melalui Supabase.

| Tabel | Fungsi |
|---|---|
| profiles | Profil pengguna |
| keywords | Data keyword |
| platforms | Daftar platform sumber data |
| search_jobs | Antrean pekerjaan (teknis, untuk worker) |
| trend_snapshots | Snapshot data tren |
| trend_metrics | Metrik tren |
| related_keywords | Keyword terkait |
| ai_analyses | Hasil analisis AI |
| search_histories | Riwayat pencarian yang terlihat oleh pengguna |

Ketentuan:

- `search_jobs` adalah antrean teknis (status, retry, error); `search_histories` adalah catatan untuk pengguna. Keduanya dipisah dan dihubungkan lewat `job_id`.
- Setiap data pengguna terhubung ke `user_id` agar terisolasi.
- Semua perubahan schema lewat migration (mis. golang-migrate). Jangan menjadikan perubahan manual di dashboard Supabase sebagai satu-satunya sumber schema.
- Tambahkan index pada kolom yang sering difilter (`user_id`, `keyword_id`, `captured_at`).

## 8. Authentication dan Security

Alur: login di frontend → Supabase mengeluarkan access token → token dikirim ke Fiber di setiap request → middleware memvalidasi signature, issuer, audience, dan expiry → user ID dari token menjadi identitas pengguna.

Ketentuan:

- Jangan menyimpan service role key di frontend.
- Jangan mempercayai user ID dari request body.
- Setiap query data pengguna harus memeriksa kepemilikan.
- Credential lewat environment variables; jangan commit `.env`.
- Terapkan validasi input dan rate limiting.
- Backend tetap wajib memvalidasi JWT meskipun diakses lewat proxy Nuxt.
- Opsional (hardening): batasi Fiber agar hanya menerima traffic dari server Nuxt (private networking, allowlist IP, atau shared secret header yang ditambahkan oleh proxy).
- Gunakan RLS sebagai lapisan tambahan jika sesuai dengan pola akses database.

## 9. Background Worker

Pengambilan data tidak dijalankan langsung saat pengguna membuka halaman. Worker bertugas mengambil data provider, memperbarui snapshot, menjalankan pencarian terjadwal, memproses analisis AI, dan memperbarui status job.

Untuk MVP, `search_jobs` di PostgreSQL dipakai sebagai antrean:

- Kolom minimal: `id`, `user_id`, `type`, `payload`, `status`, `attempts`, `max_attempts`, `run_at`, `locked_at`, `last_error`, `created_at`, `updated_at`.
- Ambil job dengan `SELECT ... FOR UPDATE SKIP LOCKED` agar tidak diproses ganda.
- Retry dengan exponential backoff dan batas `max_attempts`.
- Job yang terkunci terlalu lama (`locked_at` kedaluwarsa) dikembalikan ke antrean.

Redis ditambahkan hanya jika jumlah job, concurrency, atau kebutuhan caching sudah meningkat.

## 10. REST API

| Method | Endpoint | Keterangan |
|---|---|---|
| GET | `/api/v1/me` | Informasi pengguna |
| GET | `/api/v1/dashboard` | Data dashboard |
| POST | `/api/v1/search` | Membuat pencarian (membuat job) |
| GET | `/api/v1/search/:id` | Detail dan status hasil pencarian |
| GET | `/api/v1/keywords` | Daftar keyword |
| GET | `/api/v1/keywords/:id` | Detail keyword |
| GET | `/api/v1/keywords/:id/history` | Riwayat tren |
| GET | `/api/v1/keywords/:id/related` | Keyword terkait |
| POST | `/api/v1/keywords/:id/analyze` | Meminta analisis AI |
| GET | `/api/v1/history` | Riwayat pencarian |

Semua endpoint yang membutuhkan identitas pengguna dilindungi middleware authentication. Endpoint daftar memakai pagination.

## 11. Struktur Folder

### Backend

```text
backend/
├── cmd/
│   ├── api/main.go
│   └── worker/main.go
├── internal/
│   ├── config/
│   ├── handler/
│   ├── middleware/
│   ├── service/
│   ├── repository/
│   ├── model/
│   ├── provider/
│   ├── worker/
│   └── pkg/
├── migrations/
├── tests/
├── .env.example
├── go.mod
└── README.md
```

### Frontend

```text
frontend/
├── app/
│   ├── components/
│   ├── composables/
│   ├── layouts/
│   ├── middleware/
│   ├── pages/
│   ├── plugins/
│   └── stores/
├── public/
├── server/
│   └── api/
│       └── v1/
│           └── [...path].ts   # proxy ke Fiber
├── types/
├── utils/
├── .env.example
└── package.json
```

> Folder `server/` hanya berisi proxy ke Fiber. Seluruh business logic tetap berada di backend Golang.

## 12. Menjalankan Secara Lokal

Prasyarat: Go (versi terbaru yang stabil), Node.js LTS, dan project Supabase.

```bash
# 1. Backend
cd backend
cp .env.example .env        # isi sesuai bagian Environment Variables
# jalankan migration (contoh dengan golang-migrate)
migrate -path migrations -database "$DATABASE_URL_DIRECT" up
go run ./cmd/api            # API (atau `air` untuk live reload: go install github.com/air-verse/air@latest)
go run ./cmd/worker         # worker (terminal terpisah)

# 2. Frontend
cd frontend
cp .env.example .env        # set NUXT_API_BASE=http://localhost:<PORT>
npm install
npm run dev
```

## 13. Environment Variables

### Backend

| Variabel | Keterangan |
|---|---|
| `APP_ENV` | `development` / `production` |
| `PORT` | Port API |
| `DATABASE_URL` | Koneksi pooler Supabase untuk aplikasi |
| `DATABASE_URL_DIRECT` | Koneksi langsung/session untuk migration |
| `SUPABASE_URL` | URL project Supabase |
| `SUPABASE_JWKS_URL` | Endpoint JWKS untuk validasi JWT |
| `SUPABASE_JWT_ISSUER` | Issuer yang diharapkan pada token |
| `YOUTUBE_API_KEY` | API key YouTube Data API |
| `WIKIPEDIA_CONTACT` | Email/URL kontak untuk User-Agent Wikimedia (dikirim di setiap request) |
| `OPENAI_API_KEY` | API key OpenAI (tahap lanjutan) |
| `CORS_ALLOWED_ORIGINS` | Origin yang diizinkan (opsional; browser hanya berbicara ke Nuxt, jadi cukup untuk kebutuhan lain seperti development) |

### Frontend

| Variabel | Keterangan |
|---|---|
| `NUXT_PUBLIC_SUPABASE_URL` | URL project Supabase |
| `NUXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY` | Publishable key `sb_publishable_...` (aman untuk publik) |
| `NUXT_API_BASE` | URL backend Fiber. **Privat**, hanya terbaca di server Nuxt (jangan diberi prefix `NUXT_PUBLIC_`) |

> Jangan pernah menaruh service role key atau API key pihak ketiga di variabel frontend.

## 14. Deployment

- **Frontend:** `ssr: false`, tetapi harus di-deploy sebagai server Nitro (`nuxt build`) agar proxy `server/` berfungsi, mis. Vercel, Netlify, Cloudflare, atau Node. Static hosting (`nuxt generate`) tidak cocok.
- **Backend API dan worker:** dua proses terpisah di platform yang mendukung proses Go jangka panjang (mis. Fly.io, Railway, atau VPS kecil). Jika memungkinkan, batasi akses API hanya dari server Nuxt (private networking atau allowlist).
- **Database:** Supabase Free.

Catatan: project Supabase Free dapat otomatis di-pause setelah sekitar satu minggu tanpa aktivitas, dan batas resource-nya terbatas. Pantau penggunaan dan siapkan rencana upgrade atau migrasi bila perlu.

## 15. Roadmap

Setiap sprint berisi **Tujuan**, **Langkah** (berurutan, dikerjakan satu per satu), dan **Selesai bila** (kriteria yang bisa dites). Kerjakan tiap sprint di branch pendek (`feat/...`), lalu merge ke `main`.

### Sprint 1 — Project Foundation

**Tujuan:** jalur dari browser ke database terbukti berfungsi: login di Nuxt, request lewat proxy, Fiber memvalidasi token Supabase, dan data tersimpan di PostgreSQL.

**Langkah**

1. **Rapikan repository**
   - Buat struktur `backend/` sesuai [Struktur Folder](#11-struktur-folder), tambahkan `.gitkeep` di folder kosong.
   - Taruh `README.md` di root, buat `.gitignore` di root (`.env`, `.env.*` kecuali `.env.example`, `node_modules/`, `.nuxt/`, `.output/`, binary Go).
   - Buat `backend/.env.example`, lalu buktikan `.env` diabaikan: `git check-ignore -v backend/.env`.
   - Pastikan branch utama `main`, lalu commit dan push.
2. **Buat project Supabase**
   - Buat project (region Singapore), simpan database password di password manager.
   - Aktifkan *automatic RLS* pada tabel baru.
   - Catat Project URL, Project Ref, dan **publishable key** (`sb_publishable_...`). Secret key tidak dipakai.
   - Tentukan `SUPABASE_JWKS_URL` (`https://<ref>.supabase.co/auth/v1/.well-known/jwks.json`) dan `SUPABASE_JWT_ISSUER` (`https://<ref>.supabase.co/auth/v1`). Buka URL JWKS di browser; `keys` harus berisi data (jika kosong, migrasikan ke asymmetric JWT signing keys di Project Settings).
   - Ambil connection string dari tombol **Connect**: pooler port 6543 untuk `DATABASE_URL`, session pooler port 5432 untuk `DATABASE_URL_DIRECT`. Username pooler berbentuk `postgres.<project-ref>`.
   - Aktifkan Email auth, matikan *Confirm email* untuk development, isi Site URL `http://localhost:3000`, lalu buat satu user uji (Auto Confirm).
   - Isi `backend/.env` dan pastikan tidak muncul di `git status`.
3. **Setup backend dan koneksi database**
   - `go mod init`, lalu pasang Fiber v3, GORM, driver postgres, pgx v5, Zap, dan godotenv.
   - Buat `internal/config` (baca env, validasi variabel wajib), `internal/pkg/logger`, dan `internal/pkg/database` (GORM dengan `PreferSimpleProtocol: true`, batas koneksi, dan ping saat start).
   - Buat `GET /health` yang mengecek database, dan graceful shutdown di `cmd/api/main.go`.
   - Tes: `curl localhost:8080/health` mengembalikan `{"db":"ok","status":"ok"}`.
4. **Migration pertama**
   - Pasang CLI golang-migrate (`go install -tags 'postgres' ...`) dan pastikan `migrate -version` jalan.
   - Buat migration `profiles` (`id` UUID referensi `auth.users`, `email`, `created_at`, `updated_at`) dengan `ENABLE ROW LEVEL SECURITY`.
   - Jalankan `up` memakai `DATABASE_URL_DIRECT`, verifikasi tabel di dashboard, lalu uji `down 1` dan `up` lagi.
5. **JWT middleware di Fiber**
   - Pasang `golang-jwt/jwt/v5` dan `keyfunc/v3`.
   - Buat middleware yang memvalidasi signature (JWKS), algoritma (ES256/RS256), issuer, audience `authenticated`, dan expiry; simpan `sub` sebagai user ID di context.
   - Buat group `/api/v1` terproteksi dan endpoint `GET /api/v1/me`.
   - Tes empat skenario dengan curl: tanpa token (401), token palsu (401), token valid dari user uji (200 dengan `user_id` benar), dan `/health` tetap publik.
6. **Setup frontend**
   - Inisialisasi Nuxt di `frontend/`, tambahkan Nuxt UI, Pinia, dan `@supabase/supabase-js`.
   - Isi `frontend/.env` (`NUXT_PUBLIC_SUPABASE_URL`, `NUXT_PUBLIC_SUPABASE_PUBLISHABLE_KEY`, `NUXT_API_BASE`).
   - Buat proxy `server/api/v1/[...path].ts` ke Fiber.
   - Buat plugin klien Supabase dan halaman login sederhana.
   - Setelah login, panggil `/api/v1/me` lewat proxy dengan Bearer Token dan tampilkan hasilnya.

**Selesai bila**

- [ ] `/health` mengembalikan `db: ok`.
- [ ] Tabel `profiles` ada dengan RLS aktif, `up` dan `down` teruji.
- [ ] `/api/v1/me` menolak token tidak valid dan menerima token valid.
- [ ] Login di Nuxt berhasil dan `/api/v1/me` terpanggil lewat proxy (URL backend tidak terlihat di tab Network).
- [ ] Tidak ada secret atau `.env` di Git.

### Sprint 2 — Core Backend

**Tujuan:** fondasi data dan lapisan Handler → Service → Repository siap, dengan kepemilikan data pengguna dijaga di setiap query.

**Langkah**

1. **Migration tabel inti** (satu migration per kelompok tabel, masing-masing dengan `down` dan `ENABLE ROW LEVEL SECURITY`):
   - `platforms` (seed: `youtube`, `wikipedia`, dan `google_trends` nonaktif) dan `keywords` (`user_id`, `term`, `region`, unik per `user_id` + `term` + `region`).
   - `search_jobs`: `id`, `user_id`, `type`, `payload` (JSONB), `status`, `attempts`, `max_attempts`, `run_at`, `locked_at`, `last_error`, `created_at`, `updated_at`.
   - `search_histories` (dengan `job_id`), `trend_snapshots`, `trend_metrics`, `related_keywords`, `ai_analyses`.
   - Tambahkan index untuk `user_id`, `keyword_id`, `captured_at`, dan `(status, run_at)` pada `search_jobs`.
2. **Model dan Repository**
   - Buat model GORM di `internal/model`.
   - Buat repository dengan interface di `internal/repository`, hanya untuk entitas yang sudah dipakai (Sprint 2: profile dan keyword; sisanya dibuat di sprint yang memakainya). Semua query data pengguna menerima `userID` dan memfilter `WHERE user_id = ?`.
3. **Service**
   - Buat service di `internal/service` yang bergantung pada interface repository (agar mudah dimock).
   - `ProfileService.EnsureProfile`: upsert profil dari `sub` dan `email` token saat pertama kali `/me` diakses.
4. **Handler dan routing**
   - Perluas `GET /api/v1/me` agar mengembalikan profil dari database.
   - Buat `GET /api/v1/keywords` (dengan pagination: `page`, `limit`, batas maksimum) dan `GET /api/v1/keywords/:id` (404 jika bukan milik pengguna).
5. **Validasi dan format error**
   - Pasang `go-playground/validator`; validasi body, query, dan parameter path.
   - Satukan format error: `{"error":{"code":"...","message":"..."}}` dan petakan error domain ke status HTTP yang tepat.
6. **Rate limiting dan CORS**
   - Pasang rate limiter Fiber pada `/api/v1`.
   - Atur CORS dari `CORS_ALLOWED_ORIGINS` untuk kebutuhan development.
7. **Unit test**
   - Tes service dengan repository palsu: kepemilikan data, pagination, validasi input.
   - Tes middleware auth dengan token yang dibuat lokal (valid, kedaluwarsa, issuer salah).

**Selesai bila**

- [ ] Semua migration berjalan `up` dan `down` tanpa error.
- [ ] Pengguna A tidak bisa membaca keyword milik pengguna B (dibuktikan lewat test).
- [ ] `/api/v1/me` membuat profil otomatis pada akses pertama.
- [ ] `go test ./...` hijau.

### Sprint 3 — Spike Provider Data (risiko tertinggi)

**Tujuan:** membuktikan sumber data gratis bisa dipakai secara legal dan stabil sebelum membangun UI di atasnya.

**Langkah**

1. **Provider interface**
   - Buat `TrendProvider` di `internal/provider` (`Name`, `FetchTrend`, `FetchRelated`) beserta tipe `TrendQuery` dan `TrendResult`.
   - Buat registry sederhana untuk memilih provider berdasarkan nama platform.
2. **YouTube Data API (provider pertama)**
   - Buat project di Google Cloud, aktifkan YouTube Data API v3, buat API key, batasi key ke API tersebut, simpan di `YOUTUBE_API_KEY`.
   - Implementasikan provider dengan `regionCode=ID`. Tren per keyword memakai `search.list` (kuota sendiri, 100 panggilan/hari) lalu `videos.list` untuk statistik (1 unit dari kuota umum), maksimal 100 pencarian per hari; hemat lewat deduplikasi. `chart=mostPopular` tidak bisa mencari keyword.
   - Tangani error kuota (`quotaExceeded`) dan timeout dengan jelas.
3. **Wikipedia Pageviews (provider kedua)**
   - Implementasikan provider untuk jumlah kunjungan harian per artikel di `id.wikipedia` (`access=all-access`, `agent=user`).
   - `TrendProvider` hanya untuk tren per keyword (`Term` wajib). Daftar populer tanpa keyword (`mostPopular`, artikel terpopuler harian) ditunda sampai dashboard membutuhkannya, beserta tempat penyimpanannya.
   - Kirim `User-Agent` deskriptif dengan kontak (nama aplikasi dan email/URL dari env `WIKIPEDIA_CONTACT`), patuhi batas 200 request/menit, dan tangani 404 (artikel tidak ada) sebagai hasil kosong, bukan error.
   - Petakan keyword ke judul artikel secara sederhana dan cantumkan bahwa cakupan terbatas pada topik yang punya artikel. Pemetaan memakai hasil teratas `opensearch` (redirect diselesaikan); judul terpilih dicatat di parameter.
   - `From`/`To` adalah tanggal kunjungan (UTC, inklusif), default 30 hari sampai kemarin. Hari yang tidak dikirim API tidak diisi nol (404 atau hari hilang bisa berarti nol maupun belum dimuat; data bisa terlambat lebih dari 24 jam).
   - `Region` hanya `ID`/kosong: `id.wikipedia` adalah edisi bahasa, bukan pembaca di Indonesia.
4. **Penyimpanan snapshot**
   - Simpan hasil ke `trend_snapshots` dan `trend_metrics`, termasuk sumber, parameter query (keyword, region, rentang waktu), dan waktu pengambilan.
   - Buat deduplikasi: jangan simpan snapshot yang sama dalam jendela waktu tertentu. Kunci: pengguna, keyword, platform, dan rentang yang diminta (`query_params.requested_range`, ketelitian hari atau `default`); jendela 24 jam, dicek sebelum memanggil provider. Hasil kosong ikut disimpan.
   - Snapshot dan metrik disimpan dalam satu transaksi. Snapshot Wikipedia yang tumpang tindih disimpan apa adanya; pembaca mengambil nilai terbaru per `observed_at`.
   - Data YouTube berumur lebih dari 29 hari dihapus saat API start lalu tiap jam (pindah ke worker di Sprint 5). Query penghapusan ini satu-satunya yang sengaja tidak memfilter `user_id`.
5. **Google Trends API alpha (paralel, tidak memblokir)**
   - Ajukan akses lewat formulir alpha Google dengan use case yang jelas (riset tren keyword Indonesia untuk content creator).
   - Catat status pengajuan di bagian [Risiko](#19-risiko-dan-keputusan-terbuka). Jika disetujui, tambahkan sebagai provider ketiga; jika tidak, MVP tetap berjalan.
6. **Fallback related keywords**
   - Sumber fallback: Wikipedia `morelike` dari artikel hasil `opensearch`, maksimal 10; `score` = 1/peringkat (penanda urutan, bukan popularitas), `source` = `wikipedia_morelike`.
   - Disimpan di `related_keywords` (tanpa migration). Daftar lama per pengguna, keyword, dan platform diganti dalam satu transaksi; daftar berumur kurang dari 24 jam dipakai ulang. Hasil kosong tidak meninggalkan baris, jadi diambil lagi pada permintaan berikutnya. Gagal mengambil data tidak menghapus daftar lama.
7. **Tes**
   - Tes provider dengan HTTP client yang dimock (tanpa memakai kuota asli); satu tes manual terhadap API sungguhan.
   - Tes manual (butuh `.env`, menulis ke database): `SNAPSHOT_LIVE=1` dan `SNAPSHOT_USER_ID=<uuid>`, tambah `YOUTUBE_LIVE=1` untuk memakai kuota YouTube.
   - Kuota terukur (30 November 2026, jumlah request dihitung dari klien HTTP): satu snapshot YouTube baru = 1 `search.list` (jatah 100/hari) + 1 `videos.list` (1 unit dari 10.000/hari); hasil pencarian kosong hanya memakai `search.list`. Dalam 24 jam, snapshot yang sama dipakai ulang tanpa request. Jadi paling banyak 100 snapshot YouTube baru per hari untuk **semua** pengguna; dedup berlaku per pengguna, belum dibagi antar-pengguna.

**Selesai bila**

- [x] YouTube dan Wikipedia mengambil data nyata dan tersimpan di `trend_snapshots`.
- [x] Pengajuan Google Trends alpha sudah dikirim dan statusnya tercatat.
- [x] Penggunaan kuota harian terukur dan ada strategi penghematan (cache/dedup).

### Sprint 4 — Frontend Foundation

**Tujuan:** pengguna bisa login, melihat dashboard, dan menjalankan pencarian lewat UI.

**Langkah**

1. **Auth di frontend**
   - Buat plugin Supabase dan store Pinia untuk sesi (login, register, logout, refresh token otomatis).
   - Buat route middleware yang mengarahkan pengguna belum login ke halaman login.
   - Buat halaman login dan register dengan validasi dan pesan error.
2. **Lapisan API**
   - Buat composable `useApi` yang memanggil `/api/v1/...` (melalui proxy) dan menyertakan Bearer Token.
   - Tangani 401 (arahkan ke login) dan error umum (toast).
3. **Layout dan navigasi**
   - Buat layout dashboard (sidebar/header, tombol logout) dengan Nuxt UI.
4. **Endpoint pencarian** (dimajukan dari Sprint 5; dikerjakan di sesi tersendiri)
   - `POST /api/v1/search` memvalidasi input, membuat keyword milik pengguna bila belum ada, lalu mencatat `search_jobs` (status `pending`) dan `search_histories`, dan mengembalikan `job_id`. Tanpa worker dan tanpa memanggil provider.
   - `GET /api/v1/search/:id` mengembalikan status pencarian milik pengguna.
   - Body `POST`: `term` (diubah ke huruf kecil, spasi dirapikan, maksimal 100 karakter), `platform` (`youtube` atau `wikipedia`), `time_range` (`default`, `7d`, `30d`, `90d`). Region selalu `ID`. Balasan `202` dengan `job_id` dan `status`.
   - `:id` adalah `job_id`. `last_error` tidak dikirim ke klien.
   - Bila job untuk keyword, platform, dan rentang yang sama masih `pending` atau `running`, `job_id` itu dikembalikan tanpa membuat job atau riwayat baru.
5. **Halaman**
   - Dashboard (awalnya kerangka dengan data keyword terbaru).
   - Keyword Search: input keyword, pilih platform, rentang waktu, tombol cari; tampilkan status pencarian.
   - Daftar keyword dan riwayat pencarian dengan pagination.
   - `GET /api/v1/history` (`page`, `limit`) dibuat di langkah ini; `job_id` dan `status` kosong bila job-nya sudah dihapus.
   - Status pencarian diperbarui lewat tombol; polling otomatis menyusul di Sprint 5.
6. **State loading dan error**
   - Tambahkan skeleton, empty state, dan penanganan error di setiap halaman.

**Selesai bila**

- [x] Register, login, dan logout bekerja; halaman terproteksi tidak bisa dibuka tanpa login.
- [x] Pencarian dari UI membuat job dan statusnya tampil.
- [x] Tidak ada URL backend atau secret di tab Network maupun bundle frontend.

### Sprint 5 — Background Worker

**Tujuan:** pengambilan data berjalan di latar belakang secara andal, tidak di dalam request pengguna.

**Langkah**

1. **Alur pencarian berbasis job** (endpoint dasarnya dibuat di Sprint 4)
   - Sebelum worker pertama kali dijalankan, bersihkan atau batasi job `pending` yang menumpuk selama pengujian agar kuota YouTube tidak habis.
   - `GET /api/v1/search/:id` juga mengembalikan hasil; frontend melakukan polling berkala.
2. **Worker**
   - Buat `cmd/worker/main.go` dengan loop polling dan graceful shutdown.
   - Ambil job dengan satu query atomik:
     ```sql
     UPDATE search_jobs
     SET status = 'running', locked_at = now(), attempts = attempts + 1
     WHERE id = (
       SELECT id FROM search_jobs
       WHERE status = 'pending' AND run_at <= now()
       ORDER BY run_at
       FOR UPDATE SKIP LOCKED
       LIMIT 1
     )
     RETURNING *;
     ```
   - Dispatch berdasarkan `type` (`fetch_trend`, `ai_analysis`) ke handler job masing-masing.
3. **Retry dan kegagalan**
   - Jika gagal: simpan `last_error`, jadwalkan ulang dengan exponential backoff lewat `run_at`, dan tandai `failed` setelah `max_attempts`.
   - Pemulihan job macet: job `running` dengan `locked_at` terlalu lama dikembalikan ke `pending`.
4. **Scheduler**
   - Pasang `robfig/cron`; buat job terjadwal yang memperbarui snapshot keyword yang dipantau.
   - Batasi jumlah panggilan terjadwal agar kuota provider aman.
5. **Concurrency (goroutine dan channel)**
   - Worker pool: jumlah goroutine terbatas dan bisa diatur; satu dispatcher mengklaim job dan membaginya lewat channel, hanya saat ada goroutine yang menganggur (agar job tidak terkunci sambil menunggu).
   - Graceful shutdown: batalkan `context`, berhenti mengklaim job baru, lalu tunggu job yang sedang berjalan dengan `sync.WaitGroup` dan batas waktu.
   - Ambil data beberapa provider secara paralel; kegagalan satu provider tidak membatalkan hasil provider lain.
6. **Tes**
   - Tes klaim job (tidak ada pemrosesan ganda saat dua worker berjalan), retry, dan pemulihan job macet.
   - Tes worker pool dan shutdown dengan provider mock (tanpa memakai kuota asli), dijalankan dengan `go test -race`.

**Selesai bila**

- [ ] Pencarian dari UI berjalan lewat job, statusnya berubah `pending → running → done`, dan hasilnya tampil.
- [ ] Dua worker berjalan bersamaan tanpa memproses job yang sama.
- [ ] Job gagal diulang dengan backoff lalu berakhir `failed` dengan `last_error` terisi.
- [ ] Worker pool memproses beberapa job sekaligus, berhenti dengan rapi, dan lolos `go test -race`.

### Sprint 6 — Trend Analytics

**Tujuan:** data snapshot berubah menjadi insight yang bisa dibaca: arah tren, grafik, dan keyword terkait.

**Langkah**

1. **Perhitungan tren**
   - Tentukan aturan yang tertulis jelas: bandingkan rata-rata periode terbaru dengan periode sebelumnya; ambang perubahan (mis. ±10%) menentukan **Rising**, **Stable**, atau **Declining**.
   - Hanya bandingkan data dari query yang sama (nilai Google Trends bersifat relatif).
   - Simpan hasil ke `trend_metrics`; tulis unit test untuk aturan ini, termasuk kasus data sedikit.
2. **Endpoint**
   - `GET /api/v1/keywords/:id/history` (dengan rentang waktu) dan `GET /api/v1/keywords/:id/related`.
   - Lengkapi `GET /api/v1/dashboard` (keyword naik, tren terbaru, aktivitas pencarian).
3. **Frontend**
   - Komponen grafik ECharts (garis historis) dan perbandingan antar-keyword.
   - Halaman detail keyword: grafik, kategori tren, perubahan, waktu pengambilan, sumber data, related keywords.
   - Lengkapi dashboard dengan data nyata.

**Selesai bila**

- [ ] Detail keyword menampilkan grafik historis dan kategori tren yang benar.
- [ ] Related keywords tampil (atau fallback-nya) dan kosongnya ditangani dengan baik.
- [ ] Aturan Rising/Stable/Declining teruji otomatis.

### Sprint 7 — AI Integration

**Tujuan:** analisis AI yang berguna, terkendali biayanya, dan tidak menghambat request pengguna.

**Langkah**

1. **Klien OpenAI**
   - Buat service di balik interface (agar bisa dimock), baca `OPENAI_API_KEY` dari env, pasang timeout dan retry.
2. **Prompt dan output terstruktur**
   - Rancang prompt dari data snapshot dan metrik (bukan dari klaim di luar data); minta output JSON dengan skema tetap (ringkasan, kemungkinan alasan, insight, ide konten, rekomendasi keyword) dan validasi sebelum disimpan.
3. **Alur analisis**
   - `POST /api/v1/keywords/:id/analyze` membuat job `ai_analysis`; worker memanggil OpenAI dan menyimpan hasil ke `ai_analyses`.
4. **Caching dan batas biaya**
   - Gunakan ulang hasil jika data snapshot belum berubah (kunci berdasarkan keyword + hash data).
   - Terapkan batas penggunaan per pengguna per hari, dan catat jumlah token.
5. **Frontend**
   - Tampilkan ringkasan, insight, dan ide konten di halaman detail; tampilkan status loading dan error; ringkasan AI di dashboard.
6. **Tes**
   - Tes service dengan klien OpenAI palsu: parsing output, penolakan output tidak valid, batas penggunaan, cache.

**Selesai bila**

- [ ] Analisis berjalan lewat job dan tersimpan di `ai_analyses`.
- [ ] Permintaan berulang tanpa data baru tidak memanggil OpenAI lagi.
- [ ] Batas harian per pengguna bekerja.

### Sprint 8 — Stabilization

**Tujuan:** aplikasi siap dipakai: teruji, aman, cepat, dan ter-deploy.

**Langkah**

1. **Pengujian end-to-end**
   - Skenario utama dengan Playwright: register, login, cari keyword, lihat grafik, minta analisis, lihat riwayat, logout.
2. **Optimasi database**
   - Periksa query lambat dengan `EXPLAIN ANALYZE`, tambahkan index yang kurang, pastikan semua daftar memakai pagination.
3. **Penanganan error dan logging**
   - Pastikan format error konsisten, tidak ada stack trace atau detail internal ke klien, dan log terstruktur (tanpa token atau data sensitif).
4. **Security review** (centang satu per satu)
   - JWT: issuer, audience, algoritma, dan expiry tervalidasi.
   - Setiap query data pengguna memeriksa kepemilikan; tidak ada user ID dari request body.
   - RLS aktif di semua tabel `public`; pertimbangkan menonaktifkan Data API.
   - Secret hanya di environment; tidak ada secret di frontend atau Git (`git log` dicek).
   - Rate limiting aktif; CORS sempit; Fiber dibatasi hanya dari server Nuxt jika memungkinkan.
   - Jalankan `govulncheck ./...` dan `npm audit`.
5. **Deployment**
   - Deploy API dan worker sebagai dua proses terpisah (Fly.io, Railway, atau VPS), isi environment variables, dan jalankan migration sebelum rilis.
   - Deploy frontend sebagai server Nitro (`nuxt build`, bukan `nuxt generate`) dan isi `NUXT_API_BASE`.
   - Di Supabase: aktifkan kembali *Confirm email*, perbarui Site URL dan redirect URL ke domain production.
   - Buat health check dan rencana backup/restore.
6. **Dokumentasi akhir**
   - Perbarui README (cara menjalankan, deploy, environment) sesuai kondisi akhir.

**Selesai bila**

- [ ] Semua poin [Definition of Done](#18-definition-of-done) terpenuhi.
- [ ] Skenario e2e utama hijau dan checklist security tuntas.
- [ ] Aplikasi berjalan di production dengan API, worker, dan frontend yang terpisah.

### Setelah MVP — Redis

Dikerjakan setelah semua sprint selesai; MVP tetap tanpa Redis.

- Pakai untuk cache hasil pencarian atau rate limit yang dibagi antar-instance. Antrean job tetap di PostgreSQL.
- Catat kondisi sebelum dan sesudah (waktu respons, jumlah query atau panggilan provider) sebagai bukti manfaatnya.
- Aplikasi tetap berjalan bila Redis mati.
- Data YouTube di cache tetap mengikuti batas penyimpanan di [Risiko](#19-risiko-dan-keputusan-terbuka).
- Pilih hosting Redis sebelum mulai.

## 16. Prinsip Pengembangan

1. Utamakan MVP dan implementasikan fitur secara bertahap.
2. Jangan membuat fitur yang belum dibutuhkan.
3. Pisahkan business logic dari HTTP handler dan database.
4. Gunakan interface untuk integrasi provider eksternal.
5. Semua perubahan database lewat migration.
6. Gunakan pagination untuk data besar.
7. Terapkan authentication dan authorization sejak awal.
8. Buat unit test untuk business logic penting.
9. Hindari Redis sebelum ada kebutuhan nyata.
10. Gunakan layanan gratis selama masih mencukupi.

## 17. Batasan MVP

Versi awal tidak mencakup:

- Scraping bebas dari semua platform sosial media.
- Integrasi seluruh platform sekaligus.
- AI agent otonom.
- Pembayaran dan subscription.
- Infrastruktur distributed yang kompleks.
- Redis dan message broker eksternal.

## 18. Definition of Done

MVP siap ketika:

- Pengguna dapat register dan login.
- Backend Fiber memvalidasi token Supabase.
- Data pengguna terisolasi dengan benar.
- Pengguna dapat mencari keyword.
- Sistem mengambil data dari minimal satu provider.
- Hasil pencarian tersimpan di PostgreSQL.
- Data historis tampil dalam grafik.
- Related keywords tampil jika tersedia dari provider.
- Riwayat pencarian dapat dilihat.
- Error handling dan validasi memadai.
- Fitur inti memiliki test yang relevan.

## 19. Risiko dan Keputusan Terbuka

| Risiko / Keputusan | Dampak | Rencana |
|---|---|---|
| Google Trends API masih alpha | Akses belum tentu disetujui; scraping tidak resmi bisa rusak atau melanggar ToS | MVP memakai YouTube dan Wikipedia. Ajukan akses lewat [formulir alpha](https://developers.google.com/search/apis/trends#apply); tambahkan sebagai provider ketiga bila disetujui. **Status: pengajuan (non-komersial) dikirim 30 November 2026, menunggu jawaban.** |
| Cakupan Wikipedia terbatas | Hanya topik yang punya artikel yang punya time series | Tampilkan sumber di UI; gunakan YouTube untuk tren video dan keyword lain. |
| Pemetaan judul Wikipedia sederhana | Keyword bisa terpetakan ke artikel yang kurang tepat (pencocokan awalan) | Tampilkan judul artikel yang dipakai di UI. |
| Related keywords hanya dari Wikipedia | Keyword tanpa artikel tidak punya hasil; istilah gaul bisa terpetakan ke artikel yang kurang tepat (uji 30 November 2026: "mager" menghasilkan topik kesehatan jantung dan olahraga). Keyword dari judul video YouTube tidak dipakai karena termasuk data turunan (III.E.4.h). | Labeli "Topik terkait (Wikipedia)" di UI dan tampilkan artikel yang dipakai. |
| Kuota YouTube terbatas | `search.list` maksimal 100 panggilan/hari | Caching, deduplikasi snapshot, batasi pencarian terjadwal. |
| Kebijakan data YouTube | [Developer Policies](https://developers.google.com/youtube/terms/developer-policies) III.E.4.b/d: statistik yang diambil hanya dengan API key tidak boleh disimpan lebih dari 30 hari. III.E.4.h: dilarang membuat metrik turunan, termasuk skor tren (panduannya masih mengizinkan penjumlahan sederhana). | API menghapus data YouTube berumur lebih dari 29 hari (tiap jam); bila API mati, penghapusan tertunda sampai dinyalakan lagi. Grafik historis YouTube maksimal 30 hari. Putuskan sebelum Sprint 6 apakah kategori Rising/Stable/Declining boleh dihitung dari data YouTube. |
| Nilai tren relatif | Perbandingan tidak valid jika query berbeda | Simpan parameter query; bandingkan hanya dalam satu permintaan. |
| Supabase Free di-pause | Aplikasi tidak bisa diakses | Pantau aktivitas; siapkan opsi upgrade/migrasi. |
| Biaya OpenAI | Biaya tak terkendali | Caching, batas per pengguna, aktifkan setelah data stabil. |
| Hosting backend/worker belum dipilih | Blokir deployment | Putuskan sebelum Sprint 8. |

---

## Keputusan Teknologi Final

| Bagian | Keputusan |
|---|---|
| Backend | Golang + Fiber v3 |
| ORM / Driver | GORM + pgx |
| Frontend | Nuxt + Vue + TypeScript |
| UI | Nuxt UI + Tailwind CSS |
| State Management | Pinia |
| Chart | ECharts |
| Database | Supabase PostgreSQL Free |
| Authentication | Supabase Auth |
| Background Job | PostgreSQL-backed queue |
| Cache | Belum menggunakan Redis |
| AI | OpenAI API, tahap lanjutan |
| Arsitektur | REST API + Layered Architecture |

**Prioritas utama:** bangun fondasi aplikasi, authentication, database, dan alur keyword search terlebih dahulu; validasi provider data lebih awal; baru lanjutkan ke analytics, worker, dan AI.