package repositories

import (
	"errors"
	"time"

	"goalpocket-backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type FinancialRepository struct {
	db *gorm.DB
}

func NewFinancialRepository(db *gorm.DB) *FinancialRepository {
	return &FinancialRepository{db: db}
}

func (r *FinancialRepository) Upsert(record *models.FinancialRecord) error {
	return r.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "record_month"}},
		DoUpdates: clause.AssignmentColumns([]string{"monthly_income", "monthly_expense", "selected_goal_id", "updated_at"}),
	}).Create(record).Error
}

func (r *FinancialRepository) FindByUserAndMonth(userID uint64, month time.Time) (*models.FinancialRecord, error) {
	var rec models.FinancialRecord
	if err := r.db.Where("user_id = ? AND record_month = ?", userID, month).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *FinancialRepository) FindLatestByUser(userID uint64) (*models.FinancialRecord, error) {
	var rec models.FinancialRecord
	if err := r.db.Where("user_id = ?", userID).
		Order("record_month DESC, id DESC").
		First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *FinancialRepository) FindAllByUser(userID uint64) ([]models.FinancialRecord, error) {
	var recs []models.FinancialRecord
	if err := r.db.Where("user_id = ?", userID).
		Order("record_month DESC, id DESC").
		Find(&recs).Error; err != nil {
		return nil, err
	}
	return recs, nil
}

func (r *FinancialRepository) FindByIDAndUser(id, userID uint64) (*models.FinancialRecord, error) {
	var rec models.FinancialRecord
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&rec).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &rec, nil
}

func (r *FinancialRepository) Update(record *models.FinancialRecord) error {
	res := r.db.Model(&models.FinancialRecord{}).
		Where("id = ? AND user_id = ?", record.ID, record.UserID).
		Updates(map[string]interface{}{
			"monthly_income":   record.MonthlyIncome,
			"monthly_expense":  record.MonthlyExpense,
			"selected_goal_id": record.SelectedGoalID,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
