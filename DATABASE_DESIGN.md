# Rancangan Database & ERD — GoalPocket

> **Database:** `goalpocket_db` (MySQL / MariaDB via XAMPP)  
> **ORM:** GORM (Golang AutoMigrate)  
> **Charset/Collation:** `utf8mb4` / `utf8mb4_unicode_ci`  
> **Engine:** `InnoDB` (mendukung Foreign Key & transaksi ACID)  
> **Tipe Nominal Uang:** `DECIMAL(15,2)` (akurat tanpa galat floating-point)  
> **Single Source of Truth Saldo:** Saldo target **tidak** diduplikasi di `savings_goals`, melainkan dihitung dari `COALESCE(SUM(savings_transactions.amount), 0)`.

---

## 1. Entity Relationship Diagram (ERD)

```mermaid
erDiagram
    USERS ||--o{ SAVINGS_GOALS : "memiliki"
    USERS ||--o{ SAVINGS_TRANSACTIONS : "mencatat"
    USERS ||--o{ FINANCIAL_RECORDS : "menyimpan"
    USERS ||--o| SAVINGS_REMINDERS : "mengatur"
    SAVINGS_GOALS ||--o{ SAVINGS_TRANSACTIONS : "memiliki riwayat"
    SAVINGS_GOALS o|--o{ FINANCIAL_RECORDS : "referensi opsional"

    USERS {
        bigint id PK
        varchar name
        varchar email UK
        varchar password_hash
        datetime created_at
        datetime updated_at
    }

    SAVINGS_GOALS {
        bigint id PK
        bigint user_id FK
        varchar name
        enum category
        decimal target_amount
        decimal monthly_plan
        date deadline
        enum status
        datetime created_at
        datetime updated_at
    }

    SAVINGS_TRANSACTIONS {
        bigint id PK
        bigint goal_id FK
        bigint user_id FK
        decimal amount
        date transaction_date
        varchar note
        enum source_type
        datetime created_at
        datetime updated_at
    }

    FINANCIAL_RECORDS {
        bigint id PK
        bigint user_id FK
        date record_month
        decimal monthly_income
        decimal monthly_expense
        bigint selected_goal_id FK
        datetime created_at
        datetime updated_at
    }

    SAVINGS_REMINDERS {
        bigint id PK
        bigint user_id FK,UK
        boolean is_enabled
        enum frequency
        time reminder_time
        datetime created_at
        datetime updated_at
    }
```

---

## 2. Spesifikasi Tabel

### 2.1. `users`
| Kolom | Tipe Data | Constraint / Index | Keterangan |
| --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | `PK, AUTO_INCREMENT` | ID unik pengguna |
| `name` | `VARCHAR(100)` | `NOT NULL` | Nama lengkap pengguna |
| `email` | `VARCHAR(150)` | `NOT NULL, UNIQUE (ux_users_email)` | Email login |
| `password_hash` | `VARCHAR(255)` | `NOT NULL` | Hash bcrypt (tidak pernah dikembalikan ke JSON) |
| `created_at` | `DATETIME` | `NOT NULL` | Waktu dibuat |
| `updated_at` | `DATETIME` | `NOT NULL` | Waktu diperbarui |

### 2.2. `savings_goals`
| Kolom | Tipe Data | Constraint / Index | Keterangan |
| --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | `PK, AUTO_INCREMENT` | ID unik target |
| `user_id` | `BIGINT UNSIGNED` | `NOT NULL, FK → users(id) ON DELETE CASCADE, INDEX idx_savings_goals_user_status` | Pemilik target |
| `name` | `VARCHAR(100)` | `NOT NULL` | Nama target |
| `category` | `ENUM('elektronik','pendidikan','lainnya')` | `NOT NULL, DEFAULT 'lainnya'` | Kategori sesuai PDF |
| `target_amount` | `DECIMAL(15,2)` | `NOT NULL` | Nominal target tabungan |
| `monthly_plan` | `DECIMAL(15,2)` | `NOT NULL, DEFAULT 0.00` | Rencana tabungan per bulan |
| `deadline` | `DATE` | `NOT NULL, INDEX idx_savings_goals_deadline` | Tenggat waktu target |
| `status` | `ENUM('active','completed')` | `NOT NULL, DEFAULT 'active', INDEX idx_savings_goals_user_status` | Status target |
| `created_at` | `DATETIME` | `NOT NULL` | Waktu dibuat |
| `updated_at` | `DATETIME` | `NOT NULL` | Waktu diperbarui |

### 2.3. `savings_transactions`
| Kolom | Tipe Data | Constraint / Index | Keterangan |
| --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | `PK, AUTO_INCREMENT` | ID unik transaksi |
| `goal_id` | `BIGINT UNSIGNED` | `NOT NULL, FK → savings_goals(id) ON DELETE CASCADE, INDEX idx_savings_tx_goal_date` | Target tujuan setoran |
| `user_id` | `BIGINT UNSIGNED` | `NOT NULL, FK → users(id) ON DELETE CASCADE, INDEX idx_savings_tx_user_date` | Pemilik transaksi untuk isolasi data cepat |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | Nominal setoran |
| `transaction_date` | `DATE` | `NOT NULL, INDEX idx_savings_tx_goal_date, idx_savings_tx_user_date` | Tanggal setoran |
| `note` | `VARCHAR(255)` | `NULL` | Catatan opsional |
| `source_type` | `ENUM('initial','deposit')` | `NOT NULL, DEFAULT 'deposit'` | `initial` untuk tabungan awal saat buat target |
| `created_at` | `DATETIME` | `NOT NULL` | Waktu dibuat |
| `updated_at` | `DATETIME` | `NOT NULL` | Waktu diperbarui |

### 2.4. `financial_records`
| Kolom | Tipe Data | Constraint / Index | Keterangan |
| --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | `PK, AUTO_INCREMENT` | ID unik record |
| `user_id` | `BIGINT UNSIGNED` | `NOT NULL, FK → users(id) ON DELETE CASCADE, UNIQUE (ux_fin_records_user_month)` | Pemilik catatan |
| `record_month` | `DATE` | `NOT NULL, UNIQUE (ux_fin_records_user_month)` | Bulan catatan (disimpan tgl 1, mis. `2026-12-01`) |
| `monthly_income` | `DECIMAL(15,2)` | `NOT NULL, DEFAULT 0.00` | Pemasukan bulanan |
| `monthly_expense` | `DECIMAL(15,2)` | `NOT NULL, DEFAULT 0.00` | Pengeluaran bulanan |
| `selected_goal_id` | `BIGINT UNSIGNED` | `NULL, FK → savings_goals(id) ON DELETE SET NULL, INDEX idx_fin_records_selected_goal` | Target referensi analisis (opsional) |
| `created_at` | `DATETIME` | `NOT NULL` | Waktu dibuat |
| `updated_at` | `DATETIME` | `NOT NULL` | Waktu diperbarui |

### 2.5. `savings_reminders`
| Kolom | Tipe Data | Constraint / Index | Keterangan |
| --- | --- | --- | --- |
| `id` | `BIGINT UNSIGNED` | `PK, AUTO_INCREMENT` | ID unik pengaturan |
| `user_id` | `BIGINT UNSIGNED` | `NOT NULL, UNIQUE (ux_savings_reminders_user), FK → users(id) ON DELETE CASCADE` | Relasi 1:1 dengan `users` |
| `is_enabled` | `BOOLEAN` | `NOT NULL, DEFAULT FALSE` | Status pengingat aktif/nonaktif |
| `frequency` | `ENUM('daily','weekly','monthly')` | `NOT NULL, DEFAULT 'monthly'` | Frekuensi pengingat |
| `reminder_time` | `TIME` | `NULL` | Jam pengingat |
| `created_at` | `DATETIME` | `NOT NULL` | Waktu dibuat |
| `updated_at` | `DATETIME` | `NOT NULL` | Waktu diperbarui |

---

## 3. Aturan Relasi & Integritas Data

- **Penghapusan User (`ON DELETE CASCADE`):** menghapus seluruh `savings_goals`, `savings_transactions`, `financial_records`, dan `savings_reminders` milik user tersebut.
- **Penghapusan Target (`ON DELETE CASCADE`):** menghapus seluruh `savings_transactions` terkait, dan mengatur `financial_records.selected_goal_id` menjadi `NULL` (`ON DELETE SET NULL`).
- **Isolasi Data:** setiap query wajib memfilter `user_id` dari JWT claims.
- **Tanpa Data Contoh Permanen:** tidak ada seeding otomatis data prototipe ke database produksi.
