# Rencana Pengembangan — GoalPocket

> **Prinsip Eksekusi:** Bertahap dari fondasi database & autentikasi, dilanjutkan modul inti target & tabungan, kalkulator/simulasi/analisis, hingga pengujian menyeluruh. Tidak ada kode yang ditulis sebelum Anda mengonfirmasi hasil analisis dan menyetujui langkah pertama.

---

## Ringkasan Fase

| Fase | Fokus Utama | Perkiraan Output |
| --- | --- | --- |
| **Fase 0** | Konfirmasi desain & setup lingkungan | Persetujuan pertanyaan terbuka, cek XAMPP/MySQL, Go, Node.js |
| **Fase 1** | Fondasi Backend (Golang + Gin + GORM + MySQL) | Struktur folder, config `.env`, migrasi tabel, auth JWT + bcrypt |
| **Fase 2** | API Modul Inti Backend | Endpoint Dashboard, Goals CRUD, Transaksi atomik, Kalkulator, Simulasi, Analisis Keuangan |
| **Fase 3** | Fondasi Frontend (React + Vite + Tailwind CSS) | Design tokens (warna/tipografi), `AppShell` mobile-first, `BottomNav`, `AuthContext`, routing |
| **Fase 4** | Implementasi Layar Utama Frontend | 12 layar sesuai seluruh PDF referensi, terhubung penuh ke REST API |
| **Fase 5** | Fitur Pendukung & Polish | Validasi error, empty state, loading state, format Rupiah/tanggal ID, sub-halaman Profil (sesuai keputusan) |
| **Fase 6** | Pengujian & Dokumentasi Akhir | Pengujian rumus, keamanan IDOR/JWT, uji end-to-end, `README.md` cara menjalankan |

---

## Detail Tahapan

### Fase 0 — Konfirmasi & Persiapan
- [ ] Konfirmasi 6 pertanyaan terbuka pada `PROJECT_ANALYSIS.md` (terutama halaman yang belum ada PDF-nya: Lupa password, Edit Profil, Pengingat, Bantuan, Edit/Hapus Target).
- [ ] Pastikan MySQL (XAMPP), Go, dan Node.js/npm tersedia dan siap digunakan.

### Fase 1 — Fondasi Backend (`backend/`)
- [ ] Inisialisasi `go.mod` dengan dependensi: `gin-gonic/gin`, `gorm.io/gorm`, `gorm.io/driver/mysql`, `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `joho/godotenv`, `gin-contrib/cors`.
- [ ] Buat `.env.example` dan konfigurasi database MySQL XAMPP (`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, `DB_NAME`, `JWT_SECRET`, `PORT`, `CORS_ORIGIN`).
- [ ] Definisikan model GORM (`User`, `SavingGoal`, `SavingTransaction`, `FinancialProfile`, `SavingReminder`) dan jalankan migrasi.
- [ ] Implementasikan `bcrypt` helper, JWT helper, `AuthMiddleware`, serta endpoint `/health`, `/auth/register`, `/auth/login`, `/auth/logout`, `/auth/me`.

### Fase 2 — API Modul Inti Backend
- [ ] Modul **Dashboard** (`GET /dashboard`) — hitung `total_saved`, `featured_goal`, dan `saving_tip` dinamis.
- [ ] Modul **Goals** (`GET/POST /goals`, `GET/PUT/DELETE /goals/:id`, `PATCH /goals/:id/plan`) — lengkap dengan filter `user_id` dan perhitungan `remaining_amount`, `progress_percent`, `predicted_date`.
- [ ] Modul **Transactions** (`GET/POST /goals/:id/transactions`, opsional `DELETE`) — gunakan `db.Transaction` agar saldo target dan status `active`/`completed` selalu konsisten.
- [ ] Modul **Kalkulator & Simulasi** (`POST /calculator/recommendation`, `POST /simulation/calculate`).
- [ ] Modul **Analisis Keuangan** (`GET/PUT /financial-analysis`) — simpan ke `financial_profiles` dan evaluasi 3 status kelayakan.
- [ ] Uji unit untuk seluruh rumus matematika & pembulatan (menggunakan contoh prototipe sebagai *test case*, bukan data seed permanen).

### Fase 3 — Fondasi Frontend (`frontend/`)
- [ ] Inisialisasi Vite + React + JavaScript dan konfigurasi Tailwind CSS.
- [ ] Definisikan token warna GoalPocket di Tailwind (`primary`, `mint`, `sage`, `bg`, `muted`).
- [ ] Bangun komponen reusable (`MobileLayout`, `BottomNav`, `PageHeader`, `GoalCard`, `HighlightCard`, `PrimaryButton`, `SecondaryButton`, `CurrencyInput`, `CategorySelector`, `TransactionItem`, `StatusBadge`, `SliderInput`).
- [ ] Siapkan `api/client.js`, `AuthContext`, `ProtectedRoute`, dan utilitas format Rupiah & tanggal Indonesia.

### Fase 4 — Implementasi 12 Layar Sesuai PDF
1. `LoginPage` (`GoalPocket.pdf` — 01 Login)
2. `RegisterPage` (`GoalPocket.pdf` — 02 Daftar Akun)
3. `DashboardPage` (`beranda.pdf`)
4. `GoalsListPage` (`semua_target.pdf`)
5. `AddGoalPage` (`tambah_target.pdf`)
6. `GoalDetailPage` (`detail_target.pdf`)
7. `AddDepositPage` (`catat tabungan.pdf`)
8. `SavingsHistoryPage` (`riwayat tabungan.pdf`)
9. `CalculatorPage` (`kalkulator.pdf`)
10. `SimulationPage` (`simulasi_tabungan.pdf`)
11. `FinancialAnalysisPage` (`analisis_keuangan.pdf`)
12. `ProfilePage` (`profil.pdf`)

### Fase 5 — UX Polish & Penanganan Kondisi Khusus
- [ ] Empty state yang ramah untuk akun baru (0 target, 0 setoran).
- [ ] Loading skeleton / spinner dan pesan error yang jelas dari API.
- [ ] Perapian minor dari prototipe (huruf kapital tombol `Kalkulator`, fill progress bar `Beranda`, rentang slider dinamis pada `Simulasi Tabungan`).
- [ ] Pastikan seluruh halaman dapat diakses nyaman di layar mobile maupun desktop (centered mobile frame).

### Fase 6 — Verifikasi & Uji Akhir
- [ ] Uji alur penuh: Register → Login → Tambah Target (dengan & tanpa tabungan awal) → Catat Tabungan → Cek Riwayat → Kalkulator → Simulasi → Terapkan Rencana → Analisis Keuangan → Logout.
- [ ] Uji keamanan dasar: akses endpoint tanpa JWT (`401`), akses target milik user lain (`404`), validasi nominal negatif/nol (`400`), duplikasi email (`409`).
- [ ] Pastikan tidak ada data contoh (*Laptop Baru*, dll.) yang muncul otomatis pada akun baru.
- [ ] Tulis `README.md` berisi panduan menjalankan XAMPP MySQL, Backend Go, dan Frontend Vite.

---

## Kriteria Selesai (Definition of Done)
- Seluruh 12 layar dari folder `references/` terimplementasi konsisten secara visual dan fungsional.
- Seluruh data tersimpan nyata di MySQL dan terisolasi per akun pengguna menggunakan JWT + bcrypt.
- Perhitungan kalkulator, simulasi, prediksi, dan analisis keuangan akurat dan konsisten antara frontend dan backend.
- Build frontend (`npm run build`) dan backend (`go build`) berjalan tanpa error.
