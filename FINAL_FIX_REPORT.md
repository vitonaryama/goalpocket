# FINAL FIX REPORT — GoalPocket

Tanggal: 20 Desember 2026  
Dikerjakan menggunakan: Kiro IDE  
Kondisi awal: Project sudah berfungsi penuh, pengujian sebelumnya PASS 48/48. Laporan ini mencatat perbaikan atas temuan browser audit yang belum ditangani.

---

## Ringkasan Eksekutif

Dari 6 temuan browser audit, 3 diperbaiki dengan perubahan kode, 1 sudah beres sebelum dikerjakan, dan 2 tidak memerlukan perubahan kode (dijelaskan di bawah).

| # | Temuan | Status | File Diubah |
|---|--------|--------|-------------|
| A | Favicon 404 | DIPERBAIKI | `index.html`, `public/favicon.svg` (baru) |
| B | Autocomplete form register | DIPERBAIKI | `RegisterPage.jsx` |
| C | Accessible label tombol tutup modal | SUDAH BERES | — |
| D | Sinkronisasi nilai awal slider simulasi | DIPERBAIKI | `SimulationPage.jsx` |
| E | Prediksi pencapaian setelah setoran | DIPERBAIKI | `GoalDetailPage.jsx` |
| F | React StrictMode & duplicate GET requests | TIDAK PERLU DIUBAH | — |

---

## Temuan A — Favicon 404

### Masalah
Browser secara otomatis melakukan request ke `/favicon.ico` dan `/favicon.svg` terlepas dari tag `<link>` di HTML. `index.html` sebelumnya menggunakan data URI inline (`href="data:image/svg+xml,..."`), sehingga browser tidak menemukan file fisik dan menghasilkan 404.

Folder `public/` belum ada sama sekali di project.

### Penyebab
- Tidak ada folder `frontend/public/`
- `index.html` menggunakan data URI alih-alih path ke file

### Perbaikan
1. Buat folder `frontend/public/`
2. Buat `frontend/public/favicon.svg` dengan konten SVG identitas GoalPocket (lingkaran berlapis di atas background hijau mint, identik dengan logo di halaman login)
3. Perbarui `index.html`:
   - Ganti `href="data:image/svg+xml,..."` dengan `href="/favicon.svg"`
   - Tambahkan `<link rel="shortcut icon" href="/favicon.svg" />` sebagai fallback

Vite secara otomatis meng-copy semua file dari `public/` ke `dist/` saat build — dikonfirmasi `dist/favicon.svg` hadir setelah build.

### File Diubah
- `frontend/index.html`
- `frontend/public/favicon.svg` *(file baru)*

---

## Temuan B — Autocomplete Form Login dan Register

### Masalah
Input password di halaman login dilaporkan tidak memiliki autocomplete yang sesuai. Setelah inspeksi, `LoginPage.jsx` sudah memiliki `autoComplete="email"` dan `autoComplete="current-password"` — tidak perlu diubah.

`RegisterPage.jsx` adalah yang bermasalah: keempat input (`name`, `email`, `password`, `password_confirmation`) tidak memiliki atribut `autoComplete` sama sekali.

### Penyebab
Atribut `autoComplete` tidak ditambahkan saat RegisterPage dibuat.

### Perbaikan
Tambahkan `autoComplete` ke keempat input di `RegisterPage.jsx`:

| Input | autoComplete yang ditambahkan |
|-------|-------------------------------|
| Nama Lengkap | `name` |
| Email | `email` |
| Password | `new-password` |
| Konfirmasi Password | `new-password` |

Nilai `new-password` digunakan (bukan `current-password`) karena ini form registrasi — browser password manager akan mengetahui ini adalah password baru yang perlu disimpan.

Tampilan form tidak diubah.

### File Diubah
- `frontend/src/pages/RegisterPage.jsx`

---

## Temuan C — Accessible Label Tombol Tutup Modal

### Masalah
Tombol ikon X pada modal dilaporkan tidak memiliki accessible label.

### Hasil Inspeksi
Setelah grep seluruh codebase, semua tombol tutup modal sudah memiliki `aria-label="Tutup modal"`:

| File | Baris | Modal |
|------|-------|-------|
| `LoginPage.jsx` | 124 | Modal Lupa Password |
| `ProfilePage.jsx` | 178 | Modal Edit Profil |
| `ProfilePage.jsx` | 229 | Modal Pengingat Menabung |
| `ProfilePage.jsx` | 290 | Modal Bantuan |

Tidak ada komponen UI lain yang memiliki ikon `<X>` tanpa label.

### Tindakan
**Tidak ada perubahan kode.** Temuan ini sudah tertangani di versi kode saat ini.

---

## Temuan D — Sinkronisasi Nilai Awal Slider Simulasi

### Masalah
Label di halaman Simulasi Tabungan menampilkan nilai berbeda dari posisi aktual slider. Contoh: label menampilkan Rp354.167, slider snap ke Rp350.000 karena step=25.000.

### Penyebab
State `simulatedMonthly` diinisialisasi langsung dari `monthly_plan` (misalnya 354.167) tanpa di-snap ke kelipatan `step` (25.000). Browser secara internal snap posisi slider ke nilai terdekat yang align dengan step, tetapi state React tidak ikut ter-snap, sehingga label dan posisi slider tidak sinkron.

Ini terjadi di dua jalur:
1. Nilai dari `searchParams` (lazy initializer state)
2. Nilai dari API response di dalam `useEffect`

### Perbaikan
Tambahkan fungsi `snapToStep(value, step, min, max)` di `SimulationPage.jsx`:

```js
function snapToStep(value, step, min, max) {
  const snapped = Math.round(value / step) * step;
  return Math.max(min, Math.min(max, snapped));
}
```

Fungsi ini dipanggil di dua tempat:
- **Lazy initializer state** `simulatedMonthly`: menghitung `basePlan`, `step`, `min`, `max` dari nilai searchParams, lalu snap
- **useEffect setelah API response**: snap `plan` sebelum `setSimulatedMonthly`

Contoh: `plan=354167`, `step=25000` → `Math.round(354167/25000)*25000 = 14*25000 = 350000`. Label dan slider keduanya menampilkan Rp350.000.

Slider `onChange` tidak diubah — browser `<input type="range">` selalu menghasilkan nilai yang sudah aligned dengan `step`, sehingga interaksi user tetap konsisten.

Fungsi pembulatan dan step slider dipertahankan sepenuhnya.

### File Diubah
- `frontend/src/pages/SimulationPage.jsx`

---

## Temuan E — Prediksi Pencapaian Setelah Setoran

### Masalah
Setelah mencatat setoran, prediksi pencapaian di halaman Detail Target dilaporkan masih menggunakan data lama.

### Analisis Mendalam

**Alur data setelah deposit:**
1. `AddDepositPage` POST ke `/goals/:id/transactions`
2. Backend `TransactionRepository.CreateDepositInTx` menyimpan transaksi
3. Frontend `navigate(/targets/:id, { replace: true })`
4. `GoalDetailPage` mount ulang → `useEffect[id]` terpicu → fetch `/goals/:id`
5. Backend `GoalRepository.FindByIDAndUser` menghitung `current_balance = SUM(transactions)`
6. `toGoalResponse` memanggil `PredictAchievementDate(now, remaining, monthly_plan)` dengan data terkini
7. `predicted_date` yang dikembalikan sudah mencerminkan saldo baru

Alur ini **sudah benar** — tidak ada bug struktural. Masalah hanya pada kasus edge.

**Kasus edge yang menyebabkan tampilan tidak akurat:**
- Jika `monthly_plan = 0`: `PredictAchievementDate` return `""`. Frontend sebelumnya fallback ke `goal.deadline` dengan label "Jika rutin menabung Rp0/bulan" — teks ini membingungkan dan tidak mencerminkan perubahan saldo.

### Perbaikan
Refactor kartu Prediksi Pencapaian di `GoalDetailPage.jsx` menjadi 4 kasus eksplisit:

| Kondisi | Tampilan | Label |
|---------|----------|-------|
| `remaining_amount <= 0` | "Target Tercapai!" | Teks selamat |
| `predicted_date` dari backend ada | Tanggal prediksi (berbasis saldo terkini) | "Jika rutin menabung Rp.../bulan" |
| `monthly_plan > 0`, `predicted_date` kosong | Hitung ulang di frontend via `calculateSimulation` | "Jika rutin menabung Rp.../bulan" |
| `monthly_plan = 0` | Tanggal tenggat waktu | "Atur rencana bulanan untuk prediksi yang lebih akurat" |

Import `calculateSimulation` dari `utils/finance` ditambahkan. Logika backend tidak diubah — perubahan hanya di layer presentasi frontend.

Tidak ada perubahan pada nominal rencana secara otomatis.

### File Diubah
- `frontend/src/pages/GoalDetailPage.jsx`

---

## Temuan F — React StrictMode dan Duplicate GET Requests

### Masalah
Beberapa GET request muncul dua kali di development: `/api/v1/auth/me`, `/api/v1/dashboard`, `/api/v1/goals`, `/api/v1/goals/6`.

### Analisis
React StrictMode secara sengaja memanggil `useEffect` dua kali di development mode untuk membantu mendeteksi side effects yang tidak-idempoten. Ini adalah behaviour yang didokumentasikan oleh React — **bukan bug**.

Konfirmasi tidak ada risiko:
- Semua request yang ter-double adalah GET (read-only)
- Tidak ada `POST`/`PUT`/`DELETE` di dalam `useEffect` tanpa interaksi user eksplisit
- `localStorage` di dalam effect hanya di-read, tidak ditulis
- Di production build (`npm run build`), double invocation tidak terjadi

### Tindakan
**Tidak ada perubahan kode.** StrictMode dipertahankan sesuai arahan. Menghapus StrictMode hanya akan menyembunyikan potensi bug future, bukan memperbaiki masalah nyata.

---

## File yang Diubah (Ringkasan)

```
frontend/
├── index.html                          ← link favicon diubah dari data URI ke file
├── public/
│   └── favicon.svg                     ← FILE BARU
└── src/
    └── pages/
        ├── RegisterPage.jsx            ← tambah autoComplete pada 4 input
        ├── SimulationPage.jsx          ← tambah snapToStep(), snap nilai awal slider
        └── GoalDetailPage.jsx          ← refactor kartu Prediksi Pencapaian (4 kasus)
```

Backend tidak diubah.

---

## Prinsip yang Diikuti

- Tidak menghapus fitur yang sudah berjalan
- Tidak mengubah tampilan UI/UX
- Tidak mengganti teknologi atau endpoint API
- Perubahan seminimal mungkin, terlokalisir per masalah
- Tidak mengarang hasil pengujian
