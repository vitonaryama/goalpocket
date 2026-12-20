package models

import "time"

// SavingsGoal merepresentasikan target tabungan milik seorang pengguna.
// Saldo terkumpul (CurrentBalance) tidak disimpan duplikat di tabel ini,
// melainkan dihitung dari SUM(savings_transactions.amount) sebagai single source of truth.
type SavingsGoal struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;index:idx_savings_goals_user_status,priority:1" json:"user_id"`
	Name         string    `gorm:"type:varchar(100);not null" json:"name"`
	Category     string    `gorm:"type:enum('elektronik','pendidikan','lainnya');not null;default:'lainnya'" json:"category"`
	TargetAmount float64   `gorm:"type:decimal(15,2);not null" json:"target_amount"`
	MonthlyPlan  float64   `gorm:"type:decimal(15,2);not null;default:0.00" json:"monthly_plan"`
	Deadline     time.Time `gorm:"type:date;not null;index:idx_savings_goals_deadline" json:"deadline"`
	Status       string    `gorm:"type:enum('active','completed');not null;default:'active';index:idx_savings_goals_user_status,priority:2" json:"status"`
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null" json:"updated_at"`

	// Field hasil kalkulasi dinamis (tidak dibuat sebagai kolom database).
	CurrentBalance float64 `gorm:"-" json:"current_balance"`

	User         User                 `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Transactions []SavingsTransaction `gorm:"foreignKey:GoalID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (SavingsGoal) TableName() string {
	return "savings_goals"
}
