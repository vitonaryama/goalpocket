# Laporan Pengujian Visual & Interaksi Browser — GoalPocket

> **Tanggal Pengujian:** 20 Desember 2026  
> **Target URL:** `http://localhost:5173`  
> **Status Server Lokal:** Backend (`:8080`, sudah memuat kode audit terbaru) dan Frontend (`:5173`) aktif.  
> **Rekaman Sesi Browser:** [recording.mp4](file:///C:/Users/VITO/.gemini/antigravity/brain/42032d5d-b758-41c1-a2f5-79f783bb9f6f/recording.mp4)

---

## 1. Ringkasan Hasil

| Kategori | Hasil |
| --- | --- |
| **15 Alur Interaksi Utama** | **PASS (15/15)** |
| **Kesesuaian Visual dengan PDF** | **PASS** (palet mint `#E1F3E7`, sage `#A8D5BA`, hijau utama `#2C6E49`, card rounded, format Rupiah, Bahasa Indonesia, bottom nav 4 tab) |
| **Responsive Design (Visual Screenshot)** | **PASS** di Mobile (`390×844`), Tablet (`768×1024`), dan Desktop (`1280×800`) |
| **JS Runtime Error / React Warning / CORS / Routing Error** | **PASS (0 error)** |
| **Temuan Minor (Favicon, `autocomplete`, `aria-label`)** | **FIXED** & lulus `npm run build` |
| **Overflow Script Check (`scrollWidth > innerWidth`)** | **Belum Dapat Dilakukan Secara Programatik** (`evaluate_script` dibatasi izin lingkungan; diverifikasi secara visual via screenshot di 3 ukuran layar) |

---

## 2. Detail 15 Alur Interaksi (Semua PASS)

1. **Register (`Daftar Akun`):** membuat `QA Browser` (`browser_qa@gp.test`), `POST /api/v1/auth/register [201]`, toast `"Akun berhasil dibuat!"`, masuk `/beranda`.
2. **Beranda (Empty State):** tampil `Total Tabungan Kamu: Rp0`, empty state `"Belum ada target tabungan"`, *Tips Menabung*, `+ Tambah Target Baru`, dan bottom nav.
3. **Tambah Target:** membuat `"Laptop QA"` (target `Rp6.000.000`, tabungan awal `Rp1.500.000`, tenggat `2027-12-20`, kategori `Elektronik`), toast sukses, redirect ke `/targets/6`.
4. **Detail Target:** saldo `Rp1.500.000`, `25% tercapai`, `Sisa Rp4.500.000`, *Prediksi Pencapaian* `20 Desember 2027` (`Rp375.000/bulan`).
5. **Catat Setoran:** input `Rp250.000` dengan catatan `"Setoran QA"`, pratinjau langsung berubah ke `Rp1.750.000` sebelum simpan; setelah simpan saldo berubah menjadi `Rp1.750.000` (`29% tercapai`, `Sisa Rp4.250.000`).
6. **Riwayat Tabungan:** *Total Terkumpul* `Rp1.750.000`, menampilkan `"Setoran QA"` (`+ Rp250.000`) dan `"Tabungan awal"` (`+ Rp1.500.000`).
7. **Kalkulator:** otomatis terisi `Rp6.000.000`, `Rp1.750.000`, tenggat `2027-12-20`, sisa `12 bulan (365 hari)`, rekomendasi `Rp354.167/bulan` dan `Rp11.644/hari`.
8. **Simulasi Tabungan:** menggeser slider dari `350000` ke `Rp650.000` → estimasi dinamis `7 bulan` (`20 Juli 2027`), *"Lebih cepat 5 bulan dari rencana awal"*.
9. **Terapkan Rencana:** redirect ke Detail Target dengan toast `"Rencana tabungan baru berhasil diterapkan!"`, prediksi berubah ke `20 Juli 2027` (`Rp650.000/bulan`).
10. **Refresh Halaman (`Reload`):** data di `/targets/6` dan `/beranda` tetap konsisten dari MySQL (`Rp1.750.000`, `29%`, `Rp650.000/bulan`, `20 Juli 2027`).
11. **Analisis Keuangan:**
    - Kondisi awal (`0` / `0`): tampil **`Belum Ada Data`** dengan pesan panduan input pemasukan & pengeluaran.
    - Setelah input `Rp2.000.000` / `Rp1.400.000`: *Sisa Dana per Bulan* `Rp600.000`, status **`Perlu Penyesuaian`** (*"Sisa dana kurang Rp50.000/bulan dari kebutuhan..."*).
    - Klik `"Lihat Target Tabungan"` menyimpan data (`toast` sukses) dan membuka `/targets`.
12. **Edit Profil:** mengubah nama menjadi `"QA Browser Updated"`, tersimpan dan langsung tampil di kartu profil.
13. **Pengingat Menabung:** mengaktifkan toggle, memilih `Mingguan`, menyimpan konfigurasi dengan toast sukses. *(Catatan: tetap sesuai `FINAL_AUDIT.md`, modul ini menyimpan konfigurasi saja tanpa pengiriman notifikasi otomatis.)*
14. **Logout:** `POST /api/v1/auth/logout [200]`, redirect ke `/login`.
15. **Login Ulang:** masuk kembali dengan `browser_qa@gp.test`, `/beranda` tampil dengan `Rp1.750.000` dan `"Laptop QA"` (`29%`).

---

## 3. Temuan & Perbaikan yang Sudah Diterapkan

| No | Temuan | Perbaikan |
| --- | --- | --- |
| 1 | `GET /favicon.ico [404]` di console | Ditambahkan inline SVG favicon GoalPocket di [index.html](file:///c:/GoalPocket/frontend/index.html). |
| 2 | Verbose DOM warning: input login tanpa `autocomplete` | Ditambahkan `autoComplete="email"` & `autoComplete="current-password"` di [LoginPage.jsx](file:///c:/GoalPocket/frontend/src/pages/LoginPage.jsx). |
| 3 | Tombol `X` modal tanpa `aria-label` | Ditambahkan `aria-label="Tutup modal"` pada modal di [LoginPage.jsx](file:///c:/GoalPocket/frontend/src/pages/LoginPage.jsx) dan [ProfilePage.jsx](file:///c:/GoalPocket/frontend/src/pages/ProfilePage.jsx). |

### Catatan Observasi Minor (Tidak Memblokir / Sesuai Perilaku)
- **Slider Simulasi awal:** saat nilai awal `Rp354.167`, posisi thumb berada pada kelipatan step terdekat (`350.000`) hingga slider digeser.
- **Prediksi setelah setoran:** `Prediksi Pencapaian` tetap mengikuti `monthly_plan` tersimpan hingga pengguna menerapkan rencana baru melalui Simulasi Tabungan.
- **Request GET ganda saat dev mode:** disebabkan oleh React `StrictMode` pada `vite dev` (normal dan tidak terjadi di build produksi).

---

## 4. Verifikasi Pasca-Perbaikan
- `npm run build` di `frontend/` → **PASS** (`5.73s`, `0` error).
- Akun uji `browser_qa@gp.test` sudah dihapus kembali dari `goalpocket_db.users` agar database tetap bersih.
