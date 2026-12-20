<<<<<<< HEAD
# GoalPocket

*Tabungan kecil, impian besar.*

GoalPocket adalah aplikasi perencanaan dan pelacakan target tabungan berbasis web dengan pendekatan mobile-first.

## Tech Stack

- **Frontend:** React + Vite + JavaScript + Tailwind CSS + React Router DOM + Axios + Lucide React + Recharts
- **Backend:** Golang + Gin + GORM + MySQL Driver + JWT + bcrypt + godotenv + CORS
- **Database:** MySQL (via XAMPP)

## Struktur Folder

```text
GoalPocket/
├── frontend/               # React + Vite + Tailwind CSS
│   ├── src/
│   │   ├── api/            # Konfigurasi Axios
│   │   ├── App.jsx
│   │   ├── index.css
│   │   └── main.jsx
│   ├── .env.example
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
├── backend/                # Golang + Gin + GORM
│   ├── config/             # Pembacaan environment variable (.env)
│   ├── database/           # Koneksi MySQL (GORM) & cek status
│   ├── models/             # Struct model database (tahap berikutnya)
│   ├── controllers/        # HTTP handler (termasuk health check)
│   ├── services/           # Logika bisnis (tahap berikutnya)
│   ├── repositories/       # Query database (tahap berikutnya)
│   ├── routes/             # Registrasi route API
│   ├── middleware/         # CORS & auth middleware
│   ├── utils/              # Helper response JSON standar
│   ├── .env.example
│   ├── go.mod
│   ├── go.sum
│   └── main.go
├── references/             # Desain referensi PDF
├── PROJECT_ANALYSIS.md
├── DATABASE_DESIGN.md
├── API_DOCUMENTATION.md
├── DEVELOPMENT_PLAN.md
├── .gitignore
└── README.md
```

## Prasyarat

- Node.js & npm
- Go (1.24+)
- XAMPP (untuk MySQL)

## Menjalankan Backend

1. Masuk ke folder `backend`:
   ```bash
   cd backend
   ```
2. Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
   *(Di PowerShell: `Copy-Item .env.example .env`)*
3. Sesuaikan nilai `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, dan `JWT_SECRET` di file `backend/.env`.
   - Untuk XAMPP default, biasanya `DB_USER=root`, `DB_PASSWORD=` (kosong), dan `DB_PORT=3306`.
   - Jangan pernah menaruh password asli di source code atau meng-commit file `.env`.
4. Buat database `goalpocket` di phpMyAdmin / MySQL (opsional untuk cek health check awal, wajib untuk tahap fitur database).
5. Jalankan server:
   ```bash
   go run .
   ```
   Server berjalan di `http://localhost:8080`.

## Menjalankan Frontend

1. Masuk ke folder `frontend`:
   ```bash
   cd frontend
   ```
2. (Opsional) Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
3. Jalankan development server:
   ```bash
   npm run dev
   ```
   Aplikasi berjalan di `http://localhost:5173`.

## Memeriksa Status Keduanya

1. **Cek Backend Health Check:**  
   Buka `http://localhost:8080/api/v1/health` atau jalankan:
   ```bash
   curl http://localhost:8080/api/v1/health
   ```
   Response sukses memiliki `"status": "ok"` dan field `"database"` (`"connected"` jika MySQL XAMPP aktif dan database tersedia, atau `"disconnected"` jika belum).
2. **Cek Frontend:**  
   Buka `http://localhost:5173` di browser. Halaman status setup akan otomatis memanggil `/api/v1/health` dan menampilkan status koneksi backend serta database.
=======
# goalpocket
>>>>>>> 47d0a1ded3ff7d1b17eec6b3891b0abfebf83b94
