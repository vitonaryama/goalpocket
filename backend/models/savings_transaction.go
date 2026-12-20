package models

import "time"

// SavingsTransaction merepresentasikan setiap setoran tabungan untuk satu target.
type SavingsTransaction struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	GoalID          uint64    `gorm:"not null;index:idx_savings_tx_goal_date,priority:1" json:"goal_id"`
	UserID          uint64    `gorm:"not null;index:idx_savings_tx_user_date,priority:1" json:"user_id"`
	Amount          float64   `gorm:"type:decimal(15,2);not null" json:"amount"`
	TransactionDate time.Time `gorm:"type:date;not null;index:idx_savings_tx_goal_date,priority:2;index:idx_savings_tx_user_date,priority:2" json:"transaction_date"`
	Note            *string   `gorm:"type:varchar(255)" json:"note"`
	SourceType      string    `gorm:"type:enum('initial','deposit');not null;default:'deposit'" json:"source_type"`
	CreatedAt       time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt       time.Time `gorm:"not null" json:"updated_at"`

	Goal SavingsGoal `gorm:"foreignKey:GoalID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	User User        `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (SavingsTransaction) TableName() string {
	return "savings_transactions"
}
