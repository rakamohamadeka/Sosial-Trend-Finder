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

> **Catatan:** Proxy menyembunyikan URL backend, bukan menggantikan keamanan. Fiber tetap wajib memvalidasi JWT. Supabase Auth tetap dipanggil langsung dari browser (normal; anon key memang publik). Pendekatan ini membutuhkan frontend yang di-deploy dengan runtime server (SSR/Nitro), bukan static (`nuxt generate`).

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

Menampilkan keyword terkait dari provider. Jika provider tidak menyediakannya, gunakan fallback (misalnya diturunkan dari judul video YouTube, atau disarankan oleh AI pada tahap lanjutan).

### 5.5 Analytics

Analisis berdasarkan popularitas, perubahan dalam periode tertentu, arah tren, dan perbandingan antar-keyword. Kategori awal: **Rising**, **Stable**, **Declining**.

> **Catatan metodologi:** Nilai Google Trends bersifat relatif (skala 0–100) terhadap query yang sama. Perbandingan antar-keyword atau antar-periode hanya valid jika datanya diambil dalam satu permintaan yang sama. Simpan nilai mentah beserta parameter query (keyword, region, rentang waktu) di snapshot, dan hitung kategori tren dengan aturan yang jelas (misalnya ambang persentase perubahan antar-periode).

### 5.6 AI Trend Analysis (tahap lanjutan)

Merangkum tren, menjelaskan kemungkinan alasan sebuah keyword populer, memberi insight, ide konten, dan rekomendasi keyword terkait. Diaktifkan setelah pengumpulan data stabil. Hasil di-cache dan dibatasi per pengguna untuk mengontrol biaya.

### 5.7 Search History

Menyimpan riwayat pencarian dan hasil analisis agar dapat dilihat kembali.

## 6. Sumber Data

| Platform | Kegunaan | Catatan |
|---|---|---|
| YouTube Data API | Tren dan pencarian video | API resmi, kuota gratis 10.000 unit/hari. `search.list` memakan 100 unit per panggilan (±100 pencarian/hari). |
| Google Trends | Popularitas dan perubahan minat pencarian | Tidak ada API publik yang stabil. Lihat [Risiko](#19-risiko-dan-keputusan-terbuka). |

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
go run ./cmd/api            # API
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
| `OPENAI_API_KEY` | API key OpenAI (tahap lanjutan) |
| `CORS_ALLOWED_ORIGINS` | Origin yang diizinkan (opsional; browser hanya berbicara ke Nuxt, jadi cukup untuk kebutuhan lain seperti development) |

### Frontend

| Variabel | Keterangan |
|---|---|
| `NUXT_PUBLIC_SUPABASE_URL` | URL project Supabase |
| `NUXT_PUBLIC_SUPABASE_ANON_KEY` | Anon/publishable key (aman untuk publik) |
| `NUXT_API_BASE` | URL backend Fiber. **Privat**, hanya terbaca di server Nuxt (jangan diberi prefix `NUXT_PUBLIC_`) |

> Jangan pernah menaruh service role key atau API key pihak ketiga di variabel frontend.

## 14. Deployment

- **Frontend:** harus berjalan dengan runtime server (SSR/Nitro) agar proxy berfungsi, mis. Vercel, Netlify, Cloudflare, atau Node. Static hosting (`nuxt generate`) tidak cocok.
- **Backend API dan worker:** dua proses terpisah di platform yang mendukung proses Go jangka panjang (mis. Fly.io, Railway, atau VPS kecil). Jika memungkinkan, batasi akses API hanya dari server Nuxt (private networking atau allowlist).
- **Database:** Supabase Free.

Catatan: project Supabase Free dapat otomatis di-pause setelah sekitar satu minggu tanpa aktivitas, dan batas resource-nya terbatas. Pantau penggunaan dan siapkan rencana upgrade atau migrasi bila perlu.

## 15. Roadmap

### Sprint 1 — Project Foundation

- Membuat repository, setup backend Fiber v3 dan frontend Nuxt + Nuxt UI.
- Membuat project Supabase dan menghubungkan Fiber ke PostgreSQL (perhatikan konfigurasi pooler).
- Setup migration, Supabase Auth, dan JWT middleware.
- Membuat proxy Nuxt (`server/api/v1/[...path].ts`) ke Fiber.

### Sprint 2 — Core Backend

- Struktur Handler, Service, Repository.
- Model, migration, endpoint profil dan keyword.
- Validasi request/response dan unit test.

### Sprint 3 — Spike Provider Data (risiko tertinggi)

- Membuat provider interface.
- Integrasi YouTube Data API sebagai provider pertama.
- Evaluasi opsi Google Trends (lihat [Risiko](#19-risiko-dan-keputusan-terbuka)) dan putuskan pendekatannya.
- Menyimpan snapshot tren pertama ke database.

### Sprint 4 — Frontend Foundation

- Login/logout, dashboard layout, halaman dashboard dan keyword search.
- Integrasi frontend dengan REST API.

### Sprint 5 — Background Worker

- Job queue berbasis PostgreSQL (`SKIP LOCKED`).
- Worker pengambilan data, scheduler, retry, dan penanganan kegagalan.

### Sprint 6 — Trend Analytics

- Perhitungan perubahan tren dan kategori Rising/Stable/Declining.
- Grafik historis, related keywords, dan halaman detail keyword.

### Sprint 7 — AI Integration

- Integrasi OpenAI API, analisis tren, ringkasan, insight, dan generator ide konten.
- Caching hasil dan batas penggunaan per pengguna.

### Sprint 8 — Stabilization

- Pengujian end-to-end, optimasi query, penanganan error, dan security review.
- Deployment frontend, backend, dan worker.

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
| Google Trends tanpa API publik stabil | Provider bisa rusak, kena rate limit, atau melanggar ToS jika memakai scraping | Evaluasi di Sprint 3: Google Trends API (akses terbatas), penyedia pihak ketiga, atau mulai hanya dengan YouTube. |
| Kuota YouTube terbatas | Pencarian harian terbatas | Caching, deduplikasi snapshot, batasi pencarian terjadwal. |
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