# Analisis Proyek GoalPocket

> **Status Dokumen:** Analisis pra-implementasi (belum ada kode yang ditulis).  
> **Sumber Analisis:** Seluruh 11 file PDF (total 12 layar) di folder `references/`.  
> **Catatan Penting:** Semua angka yang muncul di PDF (seperti *Laptop Baru* Rp6.000.000, *Dana UKT* Rp4.000.000, *Liburan Semester* Rp2.000.000, pemasukan Rp2.000.000, pengeluaran Rp1.400.000, simulasi Rp500.000/bulan) adalah **contoh data prototipe** untuk ilustrasi UI dan **tidak** dijadikan data permanen untuk semua pengguna.

---

## 1. Gambaran Umum & Tech Stack

**GoalPocket** (*"Tabungan kecil, impian besar."*) adalah aplikasi perencanaan dan pelacakan target tabungan berbasis web dengan pendekatan **mobile-first**, dirancang untuk membantu pengguna (khususnya mahasiswa/individu muda) menetapkan target tabungan, mencatat setoran, menghitung kebutuhan menabung, mensimulasikan skenario percepatan, dan menilai kelayakan finansial bulanan.

| Layer | Teknologi |
| --- | --- |
| **Frontend** | React + Vite + JavaScript |
| **Styling** | Tailwind CSS |
| **Backend** | Golang + Gin |
| **ORM** | GORM |
| **Database** | MySQL (melalui XAMPP) |
| **Autentikasi** | JWT + bcrypt |

---

## 2. Inventaris File PDF & Daftar Layar

Total ditemukan **11 file PDF** (masing-masing 1 halaman) yang memuat **12 layar desain**:

| No | File PDF | Nama Layar | Status Autentikasi | Tab Bottom Nav Aktif |
| --- | --- | --- | --- | --- |
| 1 | `GoalPocket.pdf` | 01 Login | Publik | Tidak ada |
| 2 | `GoalPocket.pdf` | 02 Daftar Akun | Publik | Tidak ada |
| 3 | `beranda.pdf` | Beranda | Terautentikasi | **Beranda** |
| 4 | `semua_target.pdf` | Semua Target | Terautentikasi | **Target** |
| 5 | `tambah_target.pdf` | Tambah Target | Terautentikasi | **Target** |
| 6 | `detail_target.pdf` | Detail Target | Terautentikasi | **Target** |
| 7 | `catat tabungan.pdf` | Catat Tabungan | Terautentikasi | **Target** |
| 8 | `riwayat tabungan.pdf` | Riwayat Tabungan | Terautentikasi | **Target** |
| 9 | `kalkulator.pdf` | Kalkulator | Terautentikasi | **Target** |
| 10 | `simulasi_tabungan.pdf` | Simulasi Tabungan | Terautentikasi | **Target** |
| 11 | `analisis_keuangan.pdf` | Analisis Keuangan | Terautentikasi | **Analisis** |
| 12 | `profil.pdf` | Profil Saya | Terautentikasi | **Profil** |

---

## 3. Sistem Visual & Komponen UI Umum

Hasil pengamatan visual seluruh PDF:

- **Layout:** Mobile-first satu kolom (pada layar desktop ditampilkan di kontainer tengah berlebar mobile, mis. `max-w-[430px]`).
- **Palet Warna (estimasi dari PDF):**
  - Latar halaman: Mint sangat lembut / off-white (`#F6FAF7` / `#F7FBF8`).
  - Permukaan kartu & input: Putih (`#FFFFFF`) dengan border halus dan sudut membulat besar (`rounded-2xl`).
  - Hijau utama (judul, tombol CTA utama, progress bar aktif, tab aktif): Forest green (`#2C6E49`).
  - Mint lembut (kartu sorotan seperti *Tips Menabung*, *Prediksi Pencapaian*, *Target Dipilih*, *Total Terkumpul*, *Rekomendasi Menabung*, *Hasil Simulasi*, *Sisa Dana per Bulan*, badge *Target Realistis*, tombol sekunder, kotak ikon): Soft mint (`#E1F3E7`).
  - Kartu hero beranda (*Total Tabungan Kamu*): Sage green sedang (`#A8D5BA`).
  - Teks sekunder/placeholder: Abu-abu netral (`#6B7280`).
- **Tipografi:** Sans-serif bersih dan modern (judul tebal hijau tua, angka besar tegas untuk nominal/metrik, teks penjelas abu-abu).
- **Komponen Reusable:**
  1. `AppShell` / Mobile container + `BottomNav` (4 tab: **Beranda**, **Target**, **Analisis**, **Profil**).
  2. `PageHeader` (tombol kembali `‹`, judul halaman, subjudul deskriptif).
  3. `GoalCard` (kotak ikon kategori, nama target, label nominal target, persentase kanan atas, progress bar).
  4. `HighlightCard` (varian `sage` untuk hero total tabungan dan varian `mint` untuk tips/prediksi/hasil).
  5. `PrimaryButton` (hijau tua solid) & `SecondaryButton` (mint lembut teks hijau tua).
  6. `CurrencyInput` (input nominal Rupiah yang terformat otomatis).
  7. `CategorySelector` (3 kartu pilihan: `Elektronik`, `Pendidikan`, `Lainnya`).
  8. `TransactionItem` (catatan setoran, tanggal, nominal `+ Rp...`).
  9. `SliderInput` (untuk simulasi tabungan per bulan).
  10. `StatusBadge` (pil status seperti *Target Realistis*).

---

## 4. Analisis Detail Setiap Halaman & Komponen

### 4.1. `01 Login` (`GoalPocket.pdf`)
- **Elemen UI:**
  - Logo lingkaran konsentris dalam kotak mint lembut.
  - Judul **GoalPocket** dan tagline *"Tabungan kecil, impian besar."*.
  - Form: **Email** (`nama@email.com`), **Password** (masked).
  - Tautan **Lupa password?** (catatan: desain halaman lupa password belum tersedia di `references/`).
  - Tombol utama **Masuk** → validasi JWT login lalu arahkan ke `/beranda`.
  - Tombol sekunder **Daftar Akun** → navigasi ke `/register`.
  - Footer teks: *"Mulai perjalanan menabungmu 🌱"*.

### 4.2. `02 Daftar Akun` (`GoalPocket.pdf`)
- **Elemen UI:**
  - Header dengan tombol kembali `‹`, judul **Daftar Akun**, subjudul *"Buat akun untuk mulai menabung"*.
  - Form: **Nama Lengkap**, **Email**, **Password** (min. 8 karakter), **Konfirmasi Password**.
  - Tombol utama **Buat Akun** → registrasi user baru lalu redirect ke Login atau langsung masuk (asumsi: arahkan ke Beranda dengan token JWT atau Login; perlu konfirmasi).
  - Tombol sekunder **Sudah punya akun? Masuk** → navigasi ke `/login`.

### 4.3. `Beranda` (`beranda.pdf`)
- **Elemen UI:**
  - Sapaan *"Selamat datang 👋"* dan brand **GoalPocket**.
  - Kartu hero (**Total Tabungan Kamu**): menampilkan total nominal tabungan + motivasi *"Sedikit demi sedikit, target tercapai!"*.
    - *Catatan prototipe:* Contoh menampilkan `Rp1.500.000` (sesuai saldo *Laptop Baru*). Pada aplikasi nyata, nilai ini dihitung dinamis dari **jumlah seluruh saldo target milik pengguna** (atau empty state `Rp0` jika belum ada target).
  - Seksi **Target Tabungan** + tautan **Lihat Semua ›** (→ `/targets`).
  - Kartu ringkasan target utama/terbaru (contoh prototipe: *Laptop Baru*, target Rp6.000.000, progres 25%).
    - *Catatan visual PDF:* Progress bar di `beranda.pdf` tampak belum terisi warna hijau gelap berbeda dengan `semua_target.pdf` (indikasi minor bug visual pada file prototipe; di implementasi harus diisi sesuai persentase).
  - Kartu **Tips Menabung** (mint): contoh *"Sisihkan Rp375.000 per bulan untuk mencapai sisa target dalam 12 bulan."* (dihitung dinamis dari target aktif/utama).
  - Tombol utama **+ Tambah Target Baru** (→ `/targets/new`).
  - Bottom Navigation (tab **Beranda** aktif).

### 4.4. `Semua Target` (`semua_target.pdf`)
- **Elemen UI:**
  - Header `‹ Semua Target`, subjudul *"Kelola impian dan target tabunganmu"*.
  - Daftar `GoalCard` semua target milik pengguna (contoh prototipe: *Laptop Baru* Rp6.000.000 / 25%, *Dana UKT* Rp4.000.000 / 60%, *Liburan Semester* Rp2.000.000 / 15%).
  - Klik kartu target → navigasi ke `/targets/:id` (**Detail Target**).
  - Tombol utama **+ Buat Target Baru** (→ `/targets/new`).
  - Bottom Navigation (tab **Target** aktif).

### 4.5. `Tambah Target` (`tambah_target.pdf`)
- **Elemen UI:**
  - Header `‹ Tambah Target`, subjudul *"Tentukan impian yang ingin dicapai"*.
  - Form:
    - **Nama Target** (teks)
    - **Nominal Target** (Rupiah > 0)
    - **Tabungan Awal** (Rupiah ≥ 0, default `Rp0`)
    - **Tenggat Waktu** (tanggal)
    - **Kategori** (pilihan kartu: `Elektronik`, `Pendidikan`, `Lainnya`)
  - Tombol utama **Simpan Target** → simpan target baru (+ catat transaksi awal otomatis jika `Tabungan Awal > 0`), lalu kembali ke **Semua Target** atau **Detail Target**.
  - Bottom Navigation (tab **Target** aktif).

### 4.6. `Detail Target` (`detail_target.pdf`)
- **Elemen UI:**
  - Header `‹ Detail Target`, subjudul *"Pantau perkembangan tabunganmu"*.
  - Kartu ringkasan target: ikon kategori + nama target, label target, saldo terkumpul besar (contoh: `Rp1.500.000`), progress bar, teks kiri `"25% tercapai"`, teks kanan `"Sisa Rp4.500.000"`.
  - Kartu **Prediksi Pencapaian** (mint): tanggal estimasi (contoh: `15 November 2027`) + *"Jika rutin menabung Rp375.000/bulan"*.
  - 3 tombol aksi vertikal:
    1. **+ Catat Tabungan** (primary) → `/targets/:id/deposit`
    2. **Riwayat Tabungan** (secondary) → `/targets/:id/history`
    3. **Kalkulator** (secondary; tertulis huruf kecil `kalkulator` di PDF, dirapikan menjadi `Kalkulator` saat implementasi) → `/targets/:id/calculator`
  - Bottom Navigation (tab **Target** aktif).

### 4.7. `Catat Tabungan` (`catat tabungan.pdf`)
- **Elemen UI:**
  - Header `‹ Catat Tabungan`, subjudul *"Tambahkan uang ke target pilihanmu"*.
  - Kartu **Target Dipilih** (mint): ikon + nama target.
  - Form:
    - **Nominal Setoran** (Rupiah > 0)
    - **Tanggal Setoran** (tanggal, default hari ini)
    - **Catatan (Opsional)** (teks bebas)
  - Kartu pratinjau real-time: **Saldo setelah ditambah** (`current_balance + amount`).
  - Tombol utama **Simpan Tabungan** → simpan transaksi & perbarui saldo target (atomic DB transaction).
  - Bottom Navigation (tab **Target** aktif).

### 4.8. `Riwayat Tabungan` (`riwayat tabungan.pdf`)
- **Elemen UI:**
  - Header `‹ Riwayat Tabungan`, subjudul *"Semua setoran untuk [Nama Target]"*.
  - Kartu **Total Terkumpul** (mint): saldo terkumpul target saat ini.
  - Daftar `TransactionItem` (diurutkan terbaru di atas): catatan/judul setoran, tanggal format `DD MMM YYYY`, nominal `+ Rp...`.
    - *Catatan:* Contoh di prototipe berjumlah tepat `Rp1.500.000` (`250k + 300k + 450k + 500k`), konsisten dengan saldo *Laptop Baru*.
  - Tombol utama **+ Tambah Setoran** → `/targets/:id/deposit`.
  - Bottom Navigation (tab **Target** aktif).

### 4.9. `Kalkulator` (`kalkulator.pdf`)
- **Elemen UI:**
  - Header `‹ Kalkulator`, subjudul *"Hitung kebutuhan menabungmu"*.
  - Input (dapat terisi otomatis dari data target jika dibuka dari `Detail Target`, atau diisi manual oleh pengguna):
    - **Target Tabungan** (Rupiah)
    - **Sudah Terkumpul** (Rupiah)
    - **Sisa Waktu** (bulan)
  - Kartu **Rekomendasi Menabung** (mint):
    - Nominal per bulan besar (contoh: `Rp375.000`) + *"per bulan"*
    - Garis pemisah halus
    - Nominal per hari (contoh: *"Sekitar Rp12.500 per hari"*)
  - Tombol utama **Lihat Simulasi** → `/targets/:id/simulation` (meneruskan nilai sisa target & rencana bulanan awal).
  - Bottom Navigation (tab **Target** aktif).

### 4.10. `Simulasi Tabungan` (`simulasi_tabungan.pdf`)
- **Elemen UI:**
  - Header `‹ Simulasi Tabungan`, subjudul *"Ubah jumlah tabungan per bulan"*.
  - Kartu ringkasan: **Sisa Target** (contoh: `Rp4.500.000`), subteks *"Rencana awal: Rp375.000/bulan"*.
  - Kontrol **Tabungan per Bulan**: nilai aktif besar (contoh: `Rp500.000`) + slider dengan label batas bawah & atas (contoh di PDF: `Rp100.000` – `Rp700.000`).
  - Kartu **Hasil Simulasi** (mint):
    - Durasi besar (contoh: `9 bulan`) + *"Estimasi waktu untuk mencapai target"*
    - Perbandingan terhadap rencana awal (contoh hijau tebal: *"Lebih cepat 3 bulan dari rencana awal"*).
  - Tombol utama **Terapkan Rencana** → menyimpan `monthly_plan` baru & memperbarui `predicted_date` / `target_deadline` target di backend.
  - Bottom Navigation (tab **Target** aktif).

### 4.11. `Analisis Keuangan` (`analisis_keuangan.pdf`)
- **Elemen UI:**
  - Judul **Analisis Keuangan**, subjudul *"Apakah target tabunganmu realistis?"*.
  - Form:
    - **Pemasukan per Bulan** (Rupiah)
    - **Pengeluaran per Bulan** (Rupiah)
  - Kartu **Sisa Dana per Bulan** (mint): hasil `pemasukan - pengeluaran`.
  - Kartu evaluasi kelayakan:
    - `StatusBadge` (contoh: *Target Realistis*)
    - Teks **Kebutuhan: Rp[X]/bulan**
    - Penjelasan singkat (contoh: *"Sisa dana cukup untuk menabung dengan pengeluaran saat ini."*)
  - Tombol utama **Lihat Target Tabungan** → `/targets`.
  - Bottom Navigation (tab **Analisis** aktif).

### 4.12. `Profil Saya` (`profil.pdf`)
- **Elemen UI:**
  - Judul **Profil Saya**, subjudul *"Pengaturan akun dan preferensi"*.
  - Kartu identitas pengguna: avatar lingkaran, nama lengkap, email.
  - Daftar menu navigasi (dengan ikon kiri dan chevron `›`):
    1. **Edit Profil** (belum ada desain sub-halaman di PDF)
    2. **Pengingat Menabung** (belum ada desain sub-halaman di PDF)
    3. **Bantuan** (belum ada desain sub-halaman di PDF)
    4. **Keluar Akun** → logout (hapus token JWT & redirect ke `/login`)
  - Footer versi: `GoalPocket v1.0`.
  - Bottom Navigation (tab **Profil** aktif).

---

## 5. Peta Navigasi & Hubungan Antarhalaman

```mermaid
flowchart TD
    Login["01 Login (/login)"] -->|Daftar Akun| Register["02 Daftar Akun (/register)"]
    Register -->|Sudah punya akun / Berhasil| Login
    Login -->|Masuk berhasil| Beranda["Beranda (/beranda)"]

    Beranda -->|Lihat Semua| SemuaTarget["Semua Target (/targets)"]
    Beranda -->|Klik Kartu Target| DetailTarget["Detail Target (/targets/:id)"]
    Beranda -->|+ Tambah Target Baru| TambahTarget["Tambah Target (/targets/new)"]

    SemuaTarget -->|+ Buat Target Baru| TambahTarget
    SemuaTarget -->|Klik Kartu Target| DetailTarget
    TambahTarget -->|Simpan Target| SemuaTarget

    DetailTarget -->|+ Catat Tabungan| CatatTabungan["Catat Tabungan (/targets/:id/deposit)"]
    DetailTarget -->|Riwayat Tabungan| RiwayatTabungan["Riwayat Tabungan (/targets/:id/history)"]
    DetailTarget -->|Kalkulator| Kalkulator["Kalkulator (/targets/:id/calculator)"]

    CatatTabungan -->|Simpan Tabungan| DetailTarget
    RiwayatTabungan -->|+ Tambah Setoran| CatatTabungan
    Kalkulator -->|Lihat Simulasi| Simulasi["Simulasi Tabungan (/targets/:id/simulation)"]
    Simulasi -->|Terapkan Rencana| DetailTarget

    Analisis["Analisis Keuangan (/analysis)"] -->|Lihat Target Tabungan| SemuaTarget
    Profil["Profil Saya (/profile)"] -->|Keluar Akun| Login

    subgraph BottomNav ["Bottom Navigation (Semua Layar Terautentikasi)"]
        Tab1["Beranda"]
        Tab2["Target"]
        Tab3["Analisis"]
        Tab4["Profil"]
    end
```

---

## 6. User Flow Utama

1. **Onboarding & Autentikasi:** Buka aplikasi → Login (atau Daftar Akun → Login) → simpan JWT → masuk ke Beranda.
2. **Pembuatan Target:** Beranda / Semua Target → Tambah Target → isi nama, nominal target, tabungan awal (opsional), tenggat waktu, kategori → Simpan Target → target muncul di daftar.
3. **Pencatatan Setoran:** Semua Target → Detail Target → Catat Tabungan → isi nominal, tanggal, catatan (opsional) → lihat pratinjau saldo → Simpan Tabungan → saldo, progres, dan riwayat diperbarui otomatis.
4. **Perencanaan & Simulasi:** Detail Target → Kalkulator → tinjau rekomendasi bulanan/harian → Lihat Simulasi → geser slider nominal bulanan → bandingkan percepatan/perlambatan → Terapkan Rencana → rencana bulanan & prediksi pencapaian target diperbarui.
5. **Analisis Kelayakan Keuangan:** Tab Analisis → input pemasukan & pengeluaran bulanan → lihat sisa dana & status kelayakan terhadap kebutuhan menabung → jika kurang realistis, klik Lihat Target Tabungan untuk menyesuaikan target/rencana.
6. **Pengelolaan Akun:** Tab Profil → lihat profil / ubah profil (asumsi modal/form sederhana) / pengaturan pengingat / bantuan / Keluar Akun.

---

## 7. Rumus Kalkulator, Simulasi, Prediksi & Analisis Keuangan

Semua perhitungan berbasis bilangan bulat **Rupiah** (hindari floating point error pada penyimpanan database; gunakan `BIGINT` di MySQL dan `int64` di Go; pembulatan tampilan memakai `ceil` atau `round` yang konsisten).

### 7.1. Progres & Sisa Target
- $\text{remaining\_amount} = \max(0,\ \text{target\_amount} - \text{current\_balance})$
- $\text{progress\_percent} = \begin{cases} 100 & \text{jika } \text{target\_amount} > 0 \text{ dan } \text{current\_balance} \ge \text{target\_amount} \\ \text{round}\left(\frac{\text{current\_balance}}{\text{target\_amount}} \times 100\right) & \text{lainnya} \end{cases}$
- *Verifikasi contoh:* Target Rp6.000.000, saldo Rp1.500.000 → sisa Rp4.500.000, progres $25\%$.

### 7.2. Kalkulator Rekomendasi Menabung
- Input: `target_amount`, `current_balance`, `remaining_months` ($\ge 1$).
- $\text{remaining\_amount} = \max(0,\ \text{target\_amount} - \text{current\_balance})$
- $\text{monthly\_recommendation} = \lceil \text{remaining\_amount} / \text{remaining\_months} \rceil$
- $\text{daily\_recommendation} = \lceil \text{monthly\_recommendation} / 30 \rceil$ *(menggunakan konvensi 1 bulan = 30 hari agar sesuai contoh prototipe).*
- *Verifikasi contoh:* Sisa Rp4.500.000 / 12 bulan = **Rp375.000/bulan**; Rp375.000 / 30 = **Rp12.500/hari**.

### 7.3. Simulasi Tabungan
- Input: `remaining_amount`, `initial_monthly_plan` (mis. Rp375.000), `simulated_monthly_amount` (> 0, mis. Rp500.000).
- $\text{initial\_months} = \lceil \text{remaining\_amount} / \text{initial\_monthly\_plan} \rceil$
- $\text{simulated\_months} = \begin{cases} 0 & \text{jika } \text{remaining\_amount} = 0 \\ \lceil \text{remaining\_amount} / \text{simulated\_monthly\_amount} \rceil & \text{lainnya} \end{cases}$
- $\text{month\_diff} = \text{initial\_months} - \text{simulated\_months}$
  - Jika `month_diff > 0`: *"Lebih cepat {month_diff} bulan dari rencana awal"*
  - Jika `month_diff < 0`: *"Lebih lambat {|month_diff|} bulan dari rencana awal"*
  - Jika `month_diff == 0`: *"Sama dengan rencana awal"*
- *Verifikasi contoh:* Rp4.500.000 / Rp500.000 = **9 bulan**; $12 - 9 = 3$ → *"Lebih cepat 3 bulan dari rencana awal"*.

### 7.4. Prediksi Tanggal Pencapaian
- Berdasarkan `monthly_plan` aktif:
  - $\text{estimated\_months} = \lceil \text{remaining\_amount} / \text{monthly\_plan} \rceil$
  - $\text{predicted\_date} = \text{tanggal\_basis} + \text{estimated\_months bulan}$ (ditambah jika hari tenggat awal ingin dipertahankan; jika target sudah tercapai, `predicted_date` = tanggal setoran terakhir / status `completed`).
- *Verifikasi contoh:* Mulai 15 November 2026 + 12 bulan = **15 November 2027**.

### 7.5. Analisis Keuangan Bulanan
- Input: `monthly_income` ($\ge 0$), `monthly_expense` ($\ge 0$), `required_monthly_saving` ($\ge 0$).
- $\text{disposable\_income} = \text{monthly\_income} - \text{monthly\_expense}$
- Evaluasi status (3 kategori jelas):
  1. **Target Realistis** jika `disposable_income >= required_monthly_saving` (dan `disposable_income > 0`, atau `required_monthly_saving == 0`): *"Sisa dana cukup untuk menabung dengan pengeluaran saat ini."*
  2. **Perlu Penyesuaian** jika `0 < disposable_income < required_monthly_saving`: *"Sisa dana belum mencukupi kebutuhan tabungan bulanan. Pertimbangkan menambah waktu atau mengurangi pengeluaran."*
  3. **Tidak Realistis / Defisit** jika `disposable_income <= 0` dan `required_monthly_saving > 0`: *"Pengeluaran melebihi atau sama dengan pemasukan. Evaluasi pengeluaran bulanan terlebih dahulu."*
- *Verifikasi contoh:* Rp2.000.000 − Rp1.400.000 = **Rp600.000** ≥ Rp375.000 → **Target Realistis**.

---

## 8. Rancangan Arsitektur Frontend & Backend

### 8.1. Arsitektur Frontend (`frontend/`)
Menggunakan React + Vite + JavaScript + Tailwind CSS dengan pemisahan layer yang rapi:
- `src/api/` — instance Axios/fetch dengan interceptor JWT & handling `401`.
- `src/components/ui/` — komponen atomik sesuai desain PDF (Button, Input, Card, ProgressBar, Badge, Slider, BottomNav).
- `src/components/layout/` — `MobileLayout` (centered mobile viewport), `AuthLayout`, `ProtectedRoute`.
- `src/context/` — `AuthContext` (state user, login, register, logout, persistensi token).
- `src/pages/` — 12 halaman sesuai PDF.
- `src/utils/` — format Rupiah (`Intl.NumberFormat('id-ID')`), format tanggal Indonesia, helper kalkulasi pratinjau lokal.

### 8.2. Arsitektur Backend (`backend/`)
Menggunakan Golang + Gin + GORM dengan arsitektur berlapis (*Clean Layered Architecture*):
- `cmd/server/main.go` — entrypoint, load `.env`, koneksi DB, automigrate/SQL migration, register routes, jalankan server.
- `internal/config/` — konfigurasi environment (DB DSN, JWT secret, port, CORS origin).
- `internal/models/` — struct model GORM (`User`, `SavingGoal`, `SavingTransaction`, `FinancialProfile`, `SavingReminder`).
- `internal/dto/` — struct request/response + tag validasi `binding`.
- `internal/repository/` — query database terisolasi dengan GORM (selalu filter `user_id` untuk isolasi data).
- `internal/service/` — logika bisnis, transaksi DB atomik, hashing bcrypt, pembuatan JWT, rumus kalkulator/simulasi/analisis.
- `internal/handler/` — handler HTTP Gin, mapping error ke status code & format JSON seragam.
- `internal/middleware/` — `AuthMiddleware` (verifikasi JWT Bearer), `CORSMiddleware`, `Logger`, `Recovery`.
- `internal/utils/` — helper JWT, bcrypt, kalkulasi tanggal & pembulatan finansial.

---

## 9. Validasi Data & Keamanan

### 9.1. Validasi Data
- **Auth:** Email valid & unik (lowercase trim); password minimal 8 karakter; konfirmasi password harus cocok di frontend/DTO; nama lengkap wajib (2–100 karakter).
- **Target:** Nama wajib (1–100 karakter); nominal target > 0; tabungan awal ≥ 0; tenggat waktu harus tanggal valid di masa depan (≥ hari ini); kategori harus salah satu dari enum `elektronik`, `pendidikan`, `lainnya`.
- **Setoran:** Nominal setoran > 0; tanggal setoran valid; catatan opsional (maks. 255 karakter).
- **Kalkulator/Simulasi:** `remaining_months >= 1`; `simulated_monthly_amount > 0`; `current_balance >= 0`.
- **Analisis Keuangan:** `monthly_income >= 0`; `monthly_expense >= 0`.

### 9.2. Keamanan
- **Password Hashing:** `bcrypt` dengan cost default yang aman (`bcrypt.DefaultCost` / 10–12). Jangan pernah mengembalikan `password_hash` pada response JSON.
- **JWT Authentication:** Signing `HS256` menggunakan `JWT_SECRET` dari `.env` (bukan hardcoded); sertakan `exp` (mis. 24 jam) dan `user_id` pada claims.
- **Otorisasi Kepemilikan Data (IDOR Prevention):** Setiap query endpoint target/transaksi/analisis **wajib** menyertakan klausa `WHERE user_id = ?` dari JWT claims, bukan dari request body/query param.
- **SQL Injection Prevention:** Gunakan parameterized query GORM (hindari konkatenasi string SQL mentah).
- **Transaksi Atomik:** Penambahan/penghapusan setoran dan pembaruan `current_balance` target wajib dijalankan di dalam `db.Transaction(...)`.
- **CORS & Security Headers:** Batasi origin CORS ke URL frontend Vite (`.env`), tambahkan header dasar (`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`).
- **Rate Limiting / Error Masking:** Pesan error login dibuat generik (*"Email atau password salah"*) agar tidak membocorkan keberadaan email. Jangan tampilkan stack trace DB ke klien.

---

## 10. Pertanyaan Terbuka & Asumsi Desain (Perlu Konfirmasi)

Bagian berikut tidak ditampilkan detailnya pada PDF referensi, sehingga dicatat sebagai **asumsi / pertanyaan terbuka** (tidak mengarang desain baru):

1. **Halaman yang belum ada desain PDF-nya:**
   - **Lupa password?** pada layar Login.
   - **Edit Profil**, **Pengingat Menabung**, dan **Bantuan** pada layar Profil Saya.
   - **Edit Target** dan **Hapus Target** (belum ada tombol eksplisit di `Detail Target`).
   - *Asumsi sementara:* Saat implementasi, kita bisa membuat halaman/modal sederhana mengikuti komponen visual yang ada, atau menandai *Lupa password* / *Pengingat* sesuai prioritas yang Anda inginkan.
2. **Alur setelah Daftar Akun berhasil:** Apakah langsung login otomatis (redirect ke Beranda) atau diarahkan kembali ke halaman Login?
3. **Sumber nilai `Total Tabungan Kamu` di Beranda:** Apakah menjumlahkan seluruh saldo target aktif & selesai milik pengguna? *(Di PDF prototipe hanya tampak Rp1.500.000 walau di Semua Target ada 3 target).*
4. **Cakupan `Kebutuhan: Rp.../bulan` pada Analisis Keuangan:** Apakah dibandingkan dengan **satu target yang dipilih/utama**, atau **total kebutuhan bulanan seluruh target aktif** milik pengguna? *(Direkomendasikan: default total semua target aktif dengan opsi memilih satu target).*
5. **Rentang Slider di Simulasi Tabungan:** PDF menampilkan `Rp100.000` – `Rp700.000` (spesifik contoh *Laptop Baru*). Pada implementasi nyata, rentang slider dihitung dinamis berdasarkan `remaining_amount` / `initial_monthly_plan`, ditambah input angka manual agar fleksibel.
6. **Penyimpanan Analisis Keuangan:** Tidak ada tombol "Simpan" terpisah pada layar Analisis Keuangan. Asumsi: disimpan otomatis (debounce) atau saat tombol diklik agar data tetap ada saat pengguna membuka kembali tab Analisis.
