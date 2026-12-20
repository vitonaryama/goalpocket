# Dokumentasi REST API — GoalPocket

> **Base URL (Lokal):** `http://localhost:8080/api/v1`  
> **Format Data:** JSON (`Content-Type: application/json`)  
> **Autentikasi:** Bearer JWT (`Authorization: Bearer <token>`) untuk seluruh endpoint kecuali Auth publik & Health Check.

---

## 1. Format Response Standar

### Sukses
```json
{
  "success": true,
  "message": "Operasi berhasil",
  "data": {}
}
```

### Error
```json
{
  "success": false,
  "message": "Pesan kesalahan yang mudah dibaca pengguna",
  "errors": {
    "field": "keterangan validasi"
  }
}
```

### Kode Status HTTP Umum
| Status | Arti |
| --- | --- |
| `200 OK` | Permintaan berhasil |
| `201 Created` | Data baru berhasil dibuat |
| `400 Bad Request` | Validasi input gagal / format JSON tidak valid |
| `401 Unauthorized` | Token tidak ada, kedaluwarsa, atau kredensial login salah |
| `404 Not Found` | Data tidak ditemukan atau bukan milik pengguna tersebut |
| `409 Conflict` | Email sudah terdaftar |
| `500 Internal Server Error` | Kesalahan server |

---

## 2. Daftar Endpoint

### 2.1. Health Check
| Method | Endpoint | Auth | Deskripsi |
| --- | --- | --- | --- |
| `GET` | `/health` | Tidak | Cek status server & koneksi database |

---

### 2.2. Autentikasi (`/auth`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `POST` | `/auth/register` | Tidak | 02 Daftar Akun | Registrasi pengguna baru |
| `POST` | `/auth/login` | Tidak | 01 Login | Login & terbitkan JWT |
| `POST` | `/auth/logout` | Ya | Profil Saya | Logout sisi klien (stateless JWT) |
| `GET` | `/auth/me` | Ya | Profil Saya / Beranda | Ambil data user yang sedang login |

#### `POST /auth/register`
Request:
```json
{
  "name": "Budi Santoso",
  "email": "budi@email.com",
  "password": "password123",
  "password_confirmation": "password123"
}
```
Response `201 Created`:
```json
{
  "success": true,
  "message": "Akun berhasil dibuat",
  "data": {
    "user": {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@email.com"
    },
    "token": "<jwt_token>"
  }
}
```
*(Catatan: pengembalian `token` langsung opsional sesuai pilihan UX setelah daftar — login otomatis atau kembali ke layar Login.)*

#### `POST /auth/login`
Request:
```json
{
  "email": "budi@email.com",
  "password": "password123"
}
```
Response `200 OK`:
```json
{
  "success": true,
  "message": "Login berhasil",
  "data": {
    "token": "<jwt_token>",
    "user": {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@email.com"
    }
  }
}
```

---

### 2.3. Beranda / Dashboard (`/dashboard`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/dashboard` | Ya | Beranda | Ringkasan total tabungan, target utama, dan tips menabung |

Response `200 OK`:
```json
{
  "success": true,
  "message": "Data beranda berhasil diambil",
  "data": {
    "total_saved": 4200000,
    "active_goals_count": 3,
    "featured_goal": {
      "id": 1,
      "name": "Laptop Baru",
      "category": "elektronik",
      "target_amount": 6000000,
      "current_balance": 1500000,
      "remaining_amount": 4500000,
      "progress_percent": 25,
      "monthly_plan": 375000,
      "deadline": "2027-11-15",
      "status": "active"
    },
    "saving_tip": {
      "monthly_amount": 375000,
      "remaining_months": 12,
      "text": "Sisihkan Rp375.000 per bulan untuk mencapai sisa target dalam 12 bulan."
    }
  }
}
```
*(Jika pengguna belum memiliki target, `total_saved = 0`, `featured_goal = null`, `saving_tip = null`.)*

---

### 2.4. Target Tabungan (`/goals`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/goals` | Ya | Semua Target | Daftar semua target milik pengguna (opsional filter `?status=active`) |
| `POST` | `/goals` | Ya | Tambah Target | Buat target baru (+ setoran awal otomatis jika > 0) |
| `GET` | `/goals/:id` | Ya | Detail Target | Detail target lengkap beserta prediksi pencapaian |
| `PUT` | `/goals/:id` | Ya | Detail Target *(opsional)* | Ubah nama, kategori, nominal target, atau tenggat waktu |
| `DELETE` | `/goals/:id` | Ya | Detail Target *(opsional)* | Hapus target beserta seluruh riwayat setorannya |
| `PATCH` | `/goals/:id/plan` | Ya | Simulasi Tabungan | Terapkan `monthly_plan` baru hasil simulasi |

#### `POST /goals`
Request:
```json
{
  "name": "Laptop Baru",
  "target_amount": 6000000,
  "initial_balance": 0,
  "deadline": "2027-11-15",
  "category": "elektronik"
}
```
*Validasi:* `target_amount > 0`, `initial_balance >= 0`, `deadline >= hari ini`, `category` ∈ `["elektronik", "pendidikan", "lainnya"]`.

#### `GET /goals/:id`
Response `200 OK`:
```json
{
  "success": true,
  "message": "Detail target berhasil diambil",
  "data": {
    "id": 1,
    "name": "Laptop Baru",
    "category": "elektronik",
    "target_amount": 6000000,
    "current_balance": 1500000,
    "remaining_amount": 4500000,
    "progress_percent": 25,
    "monthly_plan": 375000,
    "deadline": "2027-11-15",
    "predicted_date": "2027-11-15",
    "estimated_months": 12,
    "status": "active"
  }
}
```

#### `PATCH /goals/:id/plan`
Request:
```json
{
  "monthly_plan": 500000
}
```
Response `200 OK`: mengembalikan detail target terbaru dengan `estimated_months` dan `predicted_date` yang sudah dihitung ulang (contoh: `9` bulan).

---

### 2.5. Setoran & Riwayat Tabungan (`/goals/:id/transactions`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/goals/:id/transactions` | Ya | Riwayat Tabungan | Daftar semua setoran target + total terkumpul |
| `POST` | `/goals/:id/transactions` | Ya | Catat Tabungan | Tambah setoran baru & perbarui saldo target (atomic transaction) |
| `DELETE` | `/goals/:id/transactions/:txId` | Ya | Riwayat Tabungan *(opsional)* | Hapus setoran & koreksi saldo target (atomic transaction) |

#### `POST /goals/:id/transactions`
Request:
```json
{
  "amount": 250000,
  "transaction_date": "2026-11-15",
  "note": "Sisa uang jajan"
}
```
Response `201 Created`:
```json
{
  "success": true,
  "message": "Tabungan berhasil dicatat",
  "data": {
    "transaction": {
      "id": 12,
      "goal_id": 1,
      "amount": 250000,
      "transaction_date": "2026-11-15",
      "note": "Sisa uang jajan",
      "source_type": "deposit"
    },
    "goal_balance": {
      "current_balance": 1750000,
      "remaining_amount": 4250000,
      "progress_percent": 29,
      "status": "active"
    }
  }
}
```

#### `GET /goals/:id/transactions`
Response `200 OK`:
```json
{
  "success": true,
  "message": "Riwayat tabungan berhasil diambil",
  "data": {
    "goal_id": 1,
    "goal_name": "Laptop Baru",
    "total_collected": 1500000,
    "transactions": [
      {
        "id": 4,
        "amount": 250000,
        "transaction_date": "2026-11-10",
        "note": "Sisa uang jajan",
        "source_type": "deposit"
      }
    ]
  }
}
```

---

### 2.6. Kalkulator & Simulasi (`/calculator` & `/simulation`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `POST` | `/calculator/recommendation` | Ya | Kalkulator | Hitung rekomendasi tabungan per bulan & per hari |
| `POST` | `/simulation/calculate` | Ya | Simulasi Tabungan | Simulasikan estimasi bulan & selisih dari rencana awal |

#### `POST /calculator/recommendation`
Request:
```json
{
  "target_amount": 6000000,
  "current_balance": 1500000,
  "remaining_months": 12
}
```
Response `200 OK`:
```json
{
  "success": true,
  "message": "Perhitungan berhasil",
  "data": {
    "remaining_amount": 4500000,
    "monthly_recommendation": 375000,
    "daily_recommendation": 12500
  }
}
```

#### `POST /simulation/calculate`
Request:
```json
{
  "remaining_amount": 4500000,
  "initial_monthly_plan": 375000,
  "simulated_monthly_amount": 500000
}
```
Response `200 OK`:
```json
{
  "success": true,
  "message": "Simulasi berhasil",
  "data": {
    "initial_months": 12,
    "simulated_months": 9,
    "month_diff": 3,
    "comparison_text": "Lebih cepat 3 bulan dari rencana awal"
  }
}
```

---

### 2.7. Analisis Keuangan (`/financial-analysis`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `GET` | `/financial-analysis` | Ya | Analisis Keuangan | Ambil profil pemasukan/pengeluaran tersimpan + evaluasi kelayakan |
| `PUT` | `/financial-analysis` | Ya | Analisis Keuangan | Simpan/perbarui pemasukan, pengeluaran & target referensi lalu evaluasi |

#### `PUT /financial-analysis`
Request:
```json
{
  "monthly_income": 2000000,
  "monthly_expense": 1400000,
  "selected_goal_id": 1
}
```
*(Jika `selected_goal_id` bernilai `null`, backend mengevaluasi terhadap total `monthly_plan` seluruh target aktif pengguna.)*

Response `200 OK`:
```json
{
  "success": true,
  "message": "Analisis keuangan berhasil diperbarui",
  "data": {
    "monthly_income": 2000000,
    "monthly_expense": 1400000,
    "disposable_income": 600000,
    "required_monthly_saving": 375000,
    "status": "realistic",
    "status_label": "Target Realistis",
    "description": "Sisa dana cukup untuk menabung dengan pengeluaran saat ini."
  }
}
```

---

### 2.8. Profil & Preferensi (`/profile`)

| Method | Endpoint | Auth | Layar Terkait | Deskripsi |
| --- | --- | --- | --- | --- |
| `PUT` | `/profile` | Ya | Edit Profil *(opsional)* | Perbarui nama lengkap / email |
| `GET` | `/profile/reminder` | Ya | Pengingat Menabung *(opsional)* | Ambil konfigurasi pengingat |
| `PUT` | `/profile/reminder` | Ya | Pengingat Menabung *(opsional)* | Simpan konfigurasi pengingat |

*(Endpoint profil lanjutan diimplementasikan sesuai keputusan Anda mengenai halaman yang belum memiliki desain PDF.)*


---

## 3. Panduan Pengujian dengan Postman

1. Pastikan **MySQL (XAMPP)** aktif dan backend berjalan:
   ```powershell
   cd backend
   go run .
   ```
2. Buat Environment di Postman dengan variabel:
   - `base_url` = `http://localhost:8080/api/v1`
   - `token` = *(kosongkan, akan diisi otomatis)*
3. Jalankan urutan pengujian berikut:
   1. `GET {{base_url}}/health` → pastikan `"database": "connected"`.
   2. `POST {{base_url}}/auth/register` → isi `name`, `email`, `password` (min 8 karakter), `password_confirmation`.
   3. `POST {{base_url}}/auth/login` → salin nilai `data.token` ke variabel `token`.
   4. Untuk seluruh request berikutnya, buka tab **Authorization** → pilih **Bearer Token** → isi `{{token}}`:
      - `GET {{base_url}}/auth/me`
      - `PUT {{base_url}}/profile`
      - `PUT {{base_url}}/profile/reminder`
      - `POST {{base_url}}/goals` → simpan `data.id` sebagai `goal_id`.
      - `GET {{base_url}}/goals` dan `GET {{base_url}}/goals/{{goal_id}}`
      - `POST {{base_url}}/goals/{{goal_id}}/transactions`
      - `GET {{base_url}}/goals/{{goal_id}}/transactions`
      - `POST {{base_url}}/calculator/recommendation`
      - `POST {{base_url}}/simulation/calculate`
      - `PATCH {{base_url}}/goals/{{goal_id}}/plan`
      - `PUT {{base_url}}/financial-analysis`
      - `GET {{base_url}}/financial-records`
      - `GET {{base_url}}/dashboard`
      - `DELETE {{base_url}}/goals/{{goal_id}}/transactions/{{tx_id}}`
      - `DELETE {{base_url}}/goals/{{goal_id}}`
4. **Uji Keamanan:**
   - Kirim `GET {{base_url}}/goals` tanpa header `Authorization` → harus `401 Unauthorized`.
   - Daftar akun kedua dan coba akses `GET {{base_url}}/goals/{{goal_id}}` milik akun pertama → harus `404 Not Found`.
