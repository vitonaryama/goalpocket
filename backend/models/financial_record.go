package models

import "time"

// FinancialRecord menyimpan catatan pemasukan dan pengeluaran bulanan pengguna.
// RecordMonth disimpan sebagai tanggal pertama setiap bulan (mis. 2026-12-01)
// dengan unique index komposit (user_id, record_month).
type FinancialRecord struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID         uint64    `gorm:"not null;uniqueIndex:ux_fin_records_user_month,priority:1" json:"user_id"`
	RecordMonth    time.Time `gorm:"type:date;not null;uniqueIndex:ux_fin_records_user_month,priority:2" json:"record_month"`
	MonthlyIncome  float64   `gorm:"type:decimal(15,2);not null;default:0.00" json:"monthly_income"`
	MonthlyExpense float64   `gorm:"type:decimal(15,2);not null;default:0.00" json:"monthly_expense"`
	SelectedGoalID *uint64   `gorm:"index:idx_fin_records_selected_goal" json:"selected_goal_id"`
	CreatedAt      time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"not null" json:"updated_at"`

	User         User         `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	SelectedGoal *SavingsGoal `gorm:"foreignKey:SelectedGoalID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
}

func (FinancialRecord) TableName() string {
	return "financial_records"
}
