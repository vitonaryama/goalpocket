package repositories

import (
	"errors"

	"goalpocket-backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReminderRepository struct {
	db *gorm.DB
}

func NewReminderRepository(db *gorm.DB) *ReminderRepository {
	return &ReminderRepository{db: db}
}

func (r *ReminderRepository) FindByUser(userID uint64) (*models.SavingsReminder, error) {
	var rem models.SavingsReminder
	if err := r.db.Where("user_id = ?", userID).First(&rem).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rem, nil
}

func (r *ReminderRepository) Upsert(rem *models.SavingsReminder) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"is_enabled", "frequency", "reminder_time", "updated_at"}),
	}).Create(rem).Error
}
