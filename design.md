# Design Guide — Social Trend Finder

Panduan desain UI/visual untuk frontend Social Trend Finder (Nuxt + Vue + TypeScript, Nuxt UI, Tailwind CSS, ECharts). Dokumen ini adalah acuan tunggal untuk warna, tipografi, komponen, layout, dan pola tampilan data agar semua halaman konsisten.

## 1. Prinsip Desain

1. **Data dulu, dekorasi belakangan.** Antarmuka adalah alat riset: grafik, angka, dan label sumber harus paling menonjol.
2. **Jujur soal data.** Setiap angka dan grafik wajib menampilkan sumber (YouTube / Wikipedia / Google Trends), rentang waktu, dan waktu pengambilan. Nilai dari sumber berbeda tidak pernah digabung dalam satu grafik tanpa label.
3. **Tenang dan terbaca.** Latar netral, satu warna aksen, warna semantik hanya untuk makna (naik/stabil/turun, error).
4. **Status selalu terlihat.** Pencarian berjalan lewat job; pengguna harus tahu apakah job `pending`, `running`, `done`, atau `failed`.
5. **Tidak bergantung pada warna saja.** Makna tren selalu dibantu ikon dan teks.
6. **Mobile-friendly, desktop-first.** Alat riset dipakai terutama di desktop, tetapi tetap nyaman di layar kecil.
7. **Bahasa Indonesia.** Seluruh teks UI berbahasa Indonesia yang singkat dan lugas.

## 2. Warna

Gunakan token Tailwind/Nuxt UI, bukan hex acak di komponen. Nilai di bawah adalah titik awal dan boleh disesuaikan di satu tempat (`app.config.ts` dan `tailwind`).

### Warna dasar

| Peran | Light | Dark | Catatan |
|---|---|---|---|
| Primary (aksen) | `indigo-600` | `indigo-400` | Tombol utama, link, fokus, seri grafik utama |
| Latar halaman | `slate-50` | `slate-950` | |
| Permukaan (kartu) | `white` | `slate-900` | Border `slate-200` / `slate-800` |
| Teks utama | `slate-900` | `slate-50` | |
| Teks sekunder | `slate-600` | `slate-400` | Kontras minimal 4.5:1 |
| Border | `slate-200` | `slate-800` | |

### Warna semantik tren

| Kategori | Warna | Ikon | Teks |
|---|---|---|---|
| Rising | `emerald` | `i-lucide-trending-up` | "Naik" |
| Stable | `slate` | `i-lucide-minus` | "Stabil" |
| Declining | `rose` | `i-lucide-trending-down` | "Turun" |

Istilah teknis Rising/Stable/Declining boleh ditampilkan sebagai badge dengan teks Indonesia di atas, plus persentase perubahan (contoh: `+18%`).

### Warna status job

| Status | Warna | Ikon |
|---|---|---|
| pending | `slate` | `i-lucide-clock` |
| running | `indigo` | `i-lucide-loader-circle` (berputar) |
| done | `emerald` | `i-lucide-circle-check` |
| failed | `rose` | `i-lucide-circle-alert` |

### Warna per sumber data

Setiap platform punya warna tetap agar mudah dikenali di grafik dan badge. Gunakan di seluruh aplikasi.

| Sumber | Warna | Catatan |
|---|---|---|
| YouTube | `rose-500` | Jangan pakai merah ini untuk status error; error memakai ikon + teks di komponen alert |
| Wikipedia | `sky-500` | |
| Google Trends | `amber-500` | Hanya bila provider aktif |

> Karena merah YouTube dan merah "turun" dekat, selalu pasangkan keduanya dengan label dan ikon, dan jangan menaruh badge YouTube berdampingan dengan badge "Turun" tanpa pemisah visual.

## 3. Tipografi

- **Font:** Inter (fallback `ui-sans-serif, system-ui`). Angka memakai `tabular-nums` agar sejajar di tabel dan KPI.
- **Skala:**

| Peran | Kelas Tailwind |
|---|---|
| Judul halaman | `text-2xl font-semibold` |
| Judul seksi/kartu | `text-lg font-semibold` |
| Angka KPI | `text-3xl font-semibold tabular-nums` |
| Teks isi | `text-sm` / `text-base` |
| Keterangan, metadata | `text-xs text-muted` |

- Panjang baris teks isi maksimal sekitar 65–75 karakter.
- Keyword ditampilkan apa adanya (huruf kecil sesuai normalisasi backend), bukan dikapitalisasi otomatis.

## 4. Spasi, Radius, Elevasi

- Skala spasi Tailwind kelipatan 4 (`gap-4`, `p-4`, `p-6`).
- Padding kartu `p-4` (mobile) dan `p-6` (desktop). Jarak antar-kartu `gap-4`.
- Radius: kartu dan input `rounded-lg`; badge `rounded-full`.
- Elevasi minimal: andalkan border, bukan bayangan. Bayangan hanya untuk dropdown, modal, dan toast.
- Lebar konten maksimal `max-w-7xl`, di tengah, dengan padding horizontal `px-4 sm:px-6 lg:px-8`.

## 5. Konfigurasi Nuxt UI

```ts
// app/app.config.ts
export default defineAppConfig({
  ui: {
    colors: {
      primary: 'indigo',
      neutral: 'slate',
      success: 'emerald',
      error: 'rose',
      warning: 'amber',
      info: 'sky',
    },
  },
})
```

Pakai komponen Nuxt UI sebagai dasar (`UButton`, `UInput`, `USelect`, `UCard`, `UBadge`, `UTable`, `UPagination`, `USkeleton`, `UAlert`, `UToast`, `UModal`) dan hindari membuat versi sendiri kecuali perlu. Mode gelap memakai `color-mode` bawaan Nuxt UI dengan tombol pengalih di header.

## 6. Layout dan Navigasi

### Kerangka aplikasi

- **Desktop:** sidebar kiri (lebar tetap ±240px) + header tipis + area konten.
- **Mobile:** header dengan tombol menu; sidebar menjadi drawer.
- Sidebar berisi: Dashboard, Cari Keyword, Keyword Saya, Riwayat. Item aktif memakai latar `primary` transparan dan penanda di sisi kiri.
- Header berisi judul halaman, pengalih tema, dan menu pengguna (email, Keluar).

### Layout terpisah

- Halaman **Login/Register** memakai layout tanpa sidebar: kartu di tengah layar (`max-w-sm`), logo dan nama aplikasi di atas form.

### Grid

- Dashboard: 12 kolom di desktop; KPI 4 kolom per baris (`grid-cols-2 lg:grid-cols-4`), konten utama 2/3 + panel samping 1/3.
- Breakpoint: ikuti Tailwind (`sm`, `md`, `lg`, `xl`).

## 7. Halaman

### 7.1 Login / Register

- Form: email, password, tombol utama "Masuk" / "Daftar", tautan pindah antar mode.
- Validasi inline di bawah field; error server (kredensial salah) memakai `UAlert` di atas form.
- Tombol menampilkan state loading dan nonaktif saat submit.

### 7.2 Dashboard

Urutan dari atas ke bawah:

1. **Baris KPI:** keyword dipantau, pencarian hari ini, keyword naik, sisa kuota pencarian YouTube hari ini (jika tersedia).
2. **Keyword yang naik:** daftar ringkas dengan badge tren, persentase, dan sparkline kecil.
3. **Tren terbaru:** daftar snapshot terbaru dengan sumber dan waktu pengambilan.
4. **Aktivitas pencarian:** beberapa pencarian terakhir dengan status job.
5. **Ringkasan AI** (tahap lanjutan): kartu dengan label "Dibuat AI" dan tanggal analisis. Disembunyikan sebelum fitur aktif.

### 7.3 Cari Keyword

- Satu kartu form: input keyword (maks 100 karakter, dengan penghitung), pilihan platform (`youtube`, `wikipedia`), rentang waktu (`default`, `7d`, `30d`, `90d` ditampilkan sebagai "Default", "7 hari", "30 hari", "90 hari"), tombol "Cari".
- Keterangan kecil di bawah platform: batasan sumber (contoh: "Wikipedia hanya mencakup topik yang punya artikel", "YouTube dibatasi 100 pencarian baru per hari").
- Setelah submit: kartu status job di bawah form (badge status, waktu dibuat, tombol "Perbarui status"; polling otomatis menyusul di Sprint 5). Jika job sama masih berjalan, tampilkan info bahwa pencarian yang ada dipakai.
- Hasil tampil di halaman detail keyword, dengan tautan dari kartu status saat `done`.

### 7.4 Daftar Keyword

- Tabel: keyword, wilayah, terakhir diperbarui, kategori tren (badge), aksi. Pagination di bawah (`UPagination`).
- Di mobile, tabel berubah menjadi daftar kartu.

### 7.5 Detail Keyword

Urutan:

1. **Header:** nama keyword, badge tren, persentase perubahan, tombol "Analisis AI" (tahap lanjutan).
2. **Grafik historis** (lihat bagian 8) dengan pengalih sumber dan rentang waktu.
3. **Panel metadata:** sumber, query yang dipakai (keyword, region, rentang), waktu pengambilan. Untuk Wikipedia, tampilkan **judul artikel yang dipakai** agar pemetaan keyword bisa diperiksa.
4. **Topik terkait:** label "Topik terkait (Wikipedia)", daftar chip tautan, dan keterangan bahwa ini topik, bukan frasa pencarian.
5. **Analisis AI** (tahap lanjutan): ringkasan, kemungkinan alasan, insight, ide konten, rekomendasi keyword, masing-masing sebagai blok bertitle.

### 7.6 Riwayat Pencarian

- Tabel dengan pagination: waktu, keyword, platform, rentang, status. `job_id`/status kosong bila job sudah dihapus → tampilkan "—".
- Baris yang berstatus `done` bisa diklik ke detail keyword.

## 8. Grafik (ECharts)

### Aturan umum

- Satu grafik = satu sumber dan satu query. Jika menampilkan beberapa seri, semuanya harus dari sumber dan query yang sama atau grafik dipisah per sumber.
- Judul grafik berisi sumber dan satuan, contoh: "Kunjungan harian — id.wikipedia (angka absolut)" atau "Tayangan video — YouTube".
- Di bawah grafik: keterangan kecil "Diambil {tanggal}, rentang {a}–{b}".
- Sumbu Y mulai dari 0 untuk data absolut. Jangan memotong sumbu untuk melebih-lebihkan perubahan.
- Garis halus tipis (`lineStyle.width: 2`), titik hanya muncul saat hover, area di bawah garis dengan opasitas rendah (≤0.12).
- Warna seri mengikuti warna sumber (bagian 2). Untuk perbandingan antar-keyword dalam satu sumber, gunakan palet kategorikal yang berbeda dan beri label langsung pada garis atau legenda yang jelas.
- Tooltip: tanggal, nilai, nama seri. Format angka memakai locale `id-ID` (titik ribuan).
- Tema ECharts mengikuti mode terang/gelap (warna teks, garis grid, latar transparan).
- Responsif: `resize` otomatis; di mobile sembunyikan legenda ke bawah dan kurangi jumlah label sumbu.
- Aksesibilitas: sediakan ringkasan teks di bawah grafik ("Naik 18% dibanding periode sebelumnya") dan opsi "Lihat sebagai tabel".

### Batasan khusus sumber

- **YouTube:** data hanya tersedia maksimal 30 hari (kebijakan penyimpanan). Jika rentang yang dipilih lebih panjang, tampilkan catatan "Data YouTube dibatasi 30 hari" dan jangan membuat sumbu kosong.
- **Wikipedia:** hari yang tidak dikirim API tidak diisi nol; tampilkan sebagai celah pada garis, bukan turun ke 0.
- **Google Trends** (bila aktif): tampilkan label "Skala relatif" dan jangan dibandingkan secara numerik dengan sumber lain.
- Keputusan apakah kategori Rising/Stable/Declining boleh dihitung dari data YouTube masih terbuka (lihat README, Risiko). Sampai diputuskan, jangan menampilkan badge kategori untuk seri YouTube.

## 9. Komponen Khusus

| Komponen | Isi dan aturan |
|---|---|
| `TrendBadge` | Ikon + teks (Naik/Stabil/Turun) + persentase. Warna semantik bagian 2. |
| `SourceBadge` | Titik warna sumber + nama platform. Selalu ada di dekat angka/grafik. |
| `JobStatusBadge` | Ikon + teks status sesuai bagian 2. `running` berputar. |
| `KpiCard` | Label kecil, angka besar, perubahan opsional. |
| `Sparkline` | ECharts mini tanpa sumbu, tinggi ±32px, warna sesuai tren. |
| `TrendChart` | Pembungkus ECharts: judul, keterangan, loading, empty, error, tema. |
| `QueryMeta` | Daftar kecil: sumber, keyword, region, rentang, waktu pengambilan. |
| `EmptyState` | Ikon, judul singkat, penjelasan satu kalimat, satu tombol aksi. |
| `PageHeader` | Judul halaman, deskripsi singkat, slot aksi di kanan. |

## 10. State UI

Setiap halaman dan komponen data wajib menangani empat state:

1. **Loading:** `USkeleton` yang menyerupai bentuk konten (kartu, baris tabel, area grafik). Hindari spinner layar penuh.
2. **Kosong:** `EmptyState` dengan ajakan bertindak, contoh "Belum ada keyword. Mulai dengan mencari keyword pertama."
3. **Error:** `UAlert` bernada tenang dengan tombol "Coba lagi". Pesan tidak membocorkan detail internal (stack trace, URL backend). Error 401 mengarahkan ke login; error umum memakai toast.
4. **Sukses/data:** tampilan normal.

Kasus khusus:

- **Hasil kosong dari provider** (mis. artikel Wikipedia tidak ada): tampilkan "Tidak ada data untuk keyword ini di {sumber}" dan sarankan memakai platform lain.
- **Kuota YouTube habis:** pesan jelas "Kuota pencarian YouTube hari ini habis. Coba lagi besok atau gunakan Wikipedia."
- **Job `failed`:** tampilkan badge gagal dan tombol "Cari lagi"; `last_error` tidak ditampilkan ke pengguna.

## 11. Formulir

- Label selalu di atas field, bukan hanya placeholder.
- Pesan error di bawah field, warna error + ikon, dibaca screen reader (`aria-describedby`).
- Tombol utama satu per tampilan; tombol sekunder bergaya `outline`/`ghost`.
- Tombol submit menampilkan loading dan nonaktif agar tidak terkirim ganda.
- Input keyword: trim spasi, batas 100 karakter, hint singkat tentang normalisasi huruf kecil.

## 12. Umpan Balik dan Mikro-interaksi

- Toast untuk hasil aksi singkat (pencarian dibuat, berhasil keluar). Durasi 4–5 detik, bisa ditutup.
- Transisi 150–200 ms untuk hover, fokus, dan buka/tutup panel. Hormati `prefers-reduced-motion`: matikan animasi non-esensial.
- Perubahan status job memperbarui badge tanpa memuat ulang halaman.

## 13. Aksesibilitas

- Kontras teks minimal 4.5:1 (3:1 untuk teks besar dan komponen UI), di mode terang maupun gelap.
- Cincin fokus terlihat jelas (`focus-visible:ring-2`) di semua elemen interaktif; navigasi keyboard lengkap.
- Ikon yang membawa makna punya teks atau `aria-label`.
- Tren tidak hanya dibedakan lewat warna (ikon + teks selalu ada).
- Grafik punya ringkasan teks dan alternatif tabel.
- Area sentuh minimal 44×44 px di mobile.
- Atribut `lang="id"` pada `<html>`.

## 14. Konten dan Nada Bahasa

- Singkat, netral, dan informatif. Hindari klaim berlebihan tentang tren; AI hanya menyatakan "kemungkinan alasan" berdasarkan data yang ada.
- Konsistensi istilah: **keyword**, **tren**, **snapshot** (ditampilkan sebagai "data pengambilan"), **sumber**, **topik terkait**.
- Format tanggal `1 Des 2026`; waktu 24 jam dengan zona waktu pengguna. Angka memakai pemisah ribuan titik (`12.345`).
- Cantumkan pengakuan sumber di footer atau halaman tentang: data Wikipedia berlisensi CC0, YouTube Data API tunduk pada ketentuan Google.

## 15. Aset

- **Logo:** teks "Social Trend Finder" dengan ikon sederhana (grafik garis naik), satu warna `primary`; versi ikon saja untuk favicon dan sidebar yang diciutkan.
- **Ikon:** satu set saja, Lucide via Iconify (`i-lucide-*`), ukuran 16/20/24 px.
- **Ilustrasi:** tidak wajib di MVP; empty state cukup ikon besar abu-abu.

## 16. Checklist Implementasi

- [ ] `app.config.ts` memuat warna primary/neutral/semantik.
- [ ] Font Inter terpasang dan `tabular-nums` dipakai untuk angka.
- [ ] Mode terang/gelap berfungsi di semua halaman, termasuk tema ECharts.
- [ ] Layout dashboard (sidebar + header) responsif; layout auth terpisah.
- [ ] Komponen `TrendBadge`, `SourceBadge`, `JobStatusBadge`, `TrendChart`, `EmptyState` dibuat dan dipakai ulang.
- [ ] Setiap halaman data punya state loading, kosong, dan error.
- [ ] Setiap grafik menampilkan sumber, rentang, dan waktu pengambilan.
- [ ] Batasan YouTube (30 hari) dan cakupan Wikipedia terlihat di UI.
- [ ] Lolos pemeriksaan kontras dan navigasi keyboard.
- [ ] Tidak ada URL backend atau secret terlihat di tab Network maupun bundle.