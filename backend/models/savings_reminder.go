package models

import "time"

// SavingsReminder menyimpan preferensi pengingat menabung pengguna (1:1 dengan users).
type SavingsReminder struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;uniqueIndex:ux_savings_reminders_user" json:"user_id"`
	IsEnabled    bool      `gorm:"not null;default:false" json:"is_enabled"`
	Frequency    string    `gorm:"type:enum('daily','weekly','monthly');not null;default:'monthly'" json:"frequency"`
	ReminderTime *string   `gorm:"column:reminder_time;type:time(0)" json:"reminder_time"`
	CreatedAt    time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null" json:"updated_at"`

	User User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (SavingsReminder) TableName() string {
	return "savings_reminders"
}
