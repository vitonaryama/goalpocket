# Laporan Pengujian — GoalPocket

> **Tanggal Pengujian:** 20 Desember 2026  
> **Lingkungan:** Windows, Go (`go1.27.5`), Node.js (`v24.16.0`), Vite (`v6.4.6`), MySQL XAMPP (`goalpocket_db`)  
> **Catatan Kejujuran Pengujian:** Seluruh item berstatus **PASS** di bawah ini **benar-benar telah dijalankan** melalui `go test`, `go vet`, `go build`, `npm run build`, pengujian HTTP live terhadap backend Go + MySQL `goalpocket_db`, serta verifikasi perilaku saat database terputus. Item interaksi visual browser langsung ditandai **Perlu Verifikasi Manual di Browser**.

---

## 1. Ringkasan Hasil

| Kategori Pengujian | Metode | Hasil |
| --- | --- | --- |
| Backend Unit Test (`utils`) | `go test -v ./...` | **PASS** (5/5) |
| Backend Static Analysis | `go vet ./...` | **PASS** (0 issue) |
| Backend Compilation | `go build ./...` | **PASS** (0 error) |
| Frontend Production Build | `npm run build` | **PASS** (0 error, 5.59s) |
| Live REST API, Edge Cases & Security | HTTP test script vs MySQL `goalpocket_db` | **PASS** (48/48 assertions) |
| Database Disconnected Graceful Check | Startup dengan `DB_PORT=3309` | **PASS** (`status=ok`, `database=disconnected`) |
| Interaksi Visual & Console Browser | Manual di browser | **Perlu Verifikasi Manual** |

---

## 2. Detail Hasil Pengujian per Modul (48/48 Assertions Live)

### A. Koneksi Database & Health Check
- **PASS** `GET /api/v1/health` saat MySQL XAMPP aktif → `database=connected`.
- **PASS** `GET /api/v1/health` saat MySQL terputus (`DB_PORT=3309`) → server tetap hidup (tidak crash), mengembalikan `status=ok`, `database=disconnected`.

### B. Registrasi, Login, Logout & Autentikasi JWT
- **PASS** Akses endpoint privat `/dashboard` tanpa token → `HTTP 401`.
- **PASS** Format header `Authorization` salah (`not-a-bearer`) → `HTTP 401`.
- **PASS** Token JWT tidak valid (`invalid.jwt.token`) → `HTTP 401`.
- **PASS** Registrasi input kosong → `HTTP 400`.
- **PASS** Registrasi password < 8 karakter → `HTTP 400`.
- **PASS** Registrasi konfirmasi password tidak cocok → `HTTP 400`.
- **PASS** Registrasi user valid → berhasil dibuat di tabel `users`.
- **PASS** Registrasi email duplikat → `HTTP 409`.
- **PASS** Login input kosong → `HTTP 400`.
- **PASS** Login password salah → `HTTP 401`.
- **PASS** Login valid → mengembalikan JWT valid.
- **PASS** Logout (`POST /api/v1/auth/logout`) → berhasil.

### C. CRUD Target Tabungan & Proteksi IDOR
- **PASS** Tambah target nominal `0` → `HTTP 400`.
- **PASS** Tambah target nominal negatif → `HTTP 400`.
- **PASS** Tambah target kategori tidak valid → `HTTP 400`.
- **PASS** Tambah target dengan `initial_balance == target_amount` → otomatis `status=completed`, `progress_percent=100`.
- **PASS** Tambah target dengan `initial_balance=1500000` dari `6000000` → `current_balance=1500000`, `remaining_amount=4500000`.
- **PASS** Isolasi antar pengguna (IDOR) oleh User 2 terhadap target User 1:
  - `GET /goals/:id` → `HTTP 404`
  - `PUT /goals/:id` → `HTTP 404`
  - `PATCH /goals/:id/plan` → `HTTP 404`
  - `POST /goals/:id/transactions` → `HTTP 404`
  - `DELETE /goals/:id` → `HTTP 404`

### D. Setoran, Riwayat & Konsistensi Saldo
- **PASS** Setoran nominal `0` → `HTTP 400`.
- **PASS** Setoran nominal negatif → `HTTP 400`.
- **PASS** Setoran `500000` → `current_balance` konsisten menjadi `2000000`.
- **PASS** Riwayat transaksi: `total_collected=2000000` (sama persis dengan saldo aktual) dan `count=2` (`initial` + `deposit`).
- **PASS** Hapus transaksi setoran `500000` → saldo otomatis kembali menjadi `1500000`.

### E. Kalkulator, Prediksi & Simulasi Tabungan
- **PASS** Kalkulator normal (target `6000000`, saldo `1500000`, tenggat 12 bulan) → `monthly_recommendation=375000`.
- **PASS** Kalkulator target sudah tercapai → `is_achieved=true`.
- **PASS** Kalkulator tenggat sudah lewat (`2020-01-01`) → `is_overdue=true` (tanpa pembagian nol).
- **PASS** Kalkulator tenggat tepat hari ini → `remaining_days=1` (tanpa pembagian nol).
- **PASS** Kalkulator tanpa tenggat & `remaining_months=0` → `HTTP 400`.
- **PASS** Simulasi tabungan (`4000000`, rencana `400000`, simulasi `500000`) → `simulated_months=8`, `month_diff=2`.
- **PASS** Simulasi **tidak mengubah saldo aktual** (`current_balance` tetap `2000000`).

### F. Analisis Keuangan
- **PASS** Data keuangan belum tersedia → default `monthly_income=0`, `status_label="Target Realistis"` (tanpa error).
- **PASS** Pemasukan negatif → `HTTP 400`.
- **PASS** Pengeluaran > pemasukan → **`Target Tidak Realistis`**.
- **PASS** Sisa dana positif namun kurang dari kebutuhan → **`Perlu Penyesuaian`**.
- **PASS** Sisa dana cukup/surplus → **`Target Realistis`**.

### G. Profil & Pengingat Menabung
- **PASS** Pembaruan profil (`PUT /api/v1/profile`) → tersimpan.
- **PASS** Pembaruan pengingat (`PUT /api/v1/profile/reminder`) → tersimpan.
- **PASS** Ubah email ke email milik pengguna lain → `HTTP 409`.

---

## 3. Unit Test Backend (`go test -v ./utils/...`)
1. `TestRemainingAndProgress` — **PASS**
2. `TestCalculateRecommendationByDeadline` — **PASS**
3. `TestCalculateSimulation` — **PASS**
4. `TestPredictAchievementDate` — **PASS**
5. `TestEvaluateFinancialAnalysis` — **PASS**

---

## 4. Kebersihan Data Pasca-Pengujian
- Seluruh akun uji (`qa1@gp.test`, `qa2@gp.test`) telah dihapus dari `goalpocket_db.users` (tabel anak terhapus otomatis via `ON DELETE CASCADE`).
- Folder binary sementara (`backend/bin/`) telah dihapus.

---

## 5. Checklist Verifikasi Manual di Browser (Belum Dijalankan Otomatis)
Karena pengujian di atas dijalankan pada layer build/unit/API/MySQL, silakan lakukan pemeriksaan visual akhir langsung di browser (`http://localhost:5173`):
- [ ] Buka DevTools → tab **Console** dan pastikan tidak ada error merah saat navigasi antar 12 halaman.
- [ ] Uji tampilan responsif pada mode **Mobile (390px)**, **Tablet (768px)**, dan **Desktop (1280px+)**.
- [ ] Uji alur klik tombol secara langsung: Register → Tambah Target → Catat Setoran → Riwayat → Kalkulator → Simulasi → Terapkan Rencana → Analisis Keuangan → Edit Profil → Pengingat → Logout → Refresh halaman (`F5`).
