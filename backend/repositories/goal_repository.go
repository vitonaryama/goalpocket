package repositories

import (
	"errors"
	"time"

	"goalpocket-backend/models"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type GoalRepository struct {
	db *gorm.DB
}

func NewGoalRepository(db *gorm.DB) *GoalRepository {
	return &GoalRepository{db: db}
}

// Create menyimpan target baru. Jika initialBalance > 0, otomatis mencatat setoran awal
// di dalam satu database transaction agar saldo selalu bersumber dari savings_transactions.
func (r *GoalRepository) Create(goal *models.SavingsGoal, initialBalance float64, txDate time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if initialBalance >= goal.TargetAmount && goal.TargetAmount > 0 {
			goal.Status = "completed"
		} else {
			goal.Status = "active"
		}

		if err := tx.Create(goal).Error; err != nil {
			return err
		}

		if initialBalance > 0 {
			note := "Tabungan awal"
			initialTx := &models.SavingsTransaction{
				GoalID:          goal.ID,
				UserID:          goal.UserID,
				Amount:          initialBalance,
				TransactionDate: txDate,
				Note:            &note,
				SourceType:      "initial",
			}
			if err := tx.Create(initialTx).Error; err != nil {
				return err
			}
			goal.CurrentBalance = initialBalance
		}

		return nil
	})
}

func (r *GoalRepository) FindAllByUser(userID uint64, status string) ([]models.SavingsGoal, error) {
	var goals []models.SavingsGoal
	query := r.db.Where("user_id = ?", userID)
	if status == "active" || status == "completed" {
		query = query.Where("status = ?", status)
	}
	if err := query.Order("created_at DESC, id DESC").Find(&goals).Error; err != nil {
		return nil, err
	}
	if len(goals) == 0 {
		return goals, nil
	}

	// Hitung saldo dari savings_transactions secara batch (single source of truth).
	type goalSum struct {
		GoalID uint64
		Total  float64
	}
	var sums []goalSum
	if err := r.db.Model(&models.SavingsTransaction{}).
		Select("goal_id, COALESCE(SUM(amount), 0) AS total").
		Where("user_id = ?", userID).
		Group("goal_id").
		Scan(&sums).Error; err != nil {
		return nil, err
	}

	balanceMap := make(map[uint64]float64, len(sums))
	for _, s := range sums {
		balanceMap[s.GoalID] = s.Total
	}
	for i := range goals {
		goals[i].CurrentBalance = balanceMap[goals[i].ID]
	}
	return goals, nil
}

func (r *GoalRepository) FindByIDAndUser(goalID, userID uint64) (*models.SavingsGoal, error) {
	var goal models.SavingsGoal
	if err := r.db.Where("id = ? AND user_id = ?", goalID, userID).First(&goal).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	var total float64
	if err := r.db.Model(&models.SavingsTransaction{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("goal_id = ? AND user_id = ?", goal.ID, userID).
		Scan(&total).Error; err != nil {
		return nil, err
	}
	goal.CurrentBalance = total
	return &goal, nil
}

func (r *GoalRepository) Update(goal *models.SavingsGoal) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var existing models.SavingsGoal
		if err := tx.Where("id = ? AND user_id = ?", goal.ID, goal.UserID).First(&existing).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		var balance float64
		if err := tx.Model(&models.SavingsTransaction{}).
			Select("COALESCE(SUM(amount), 0)").
			Where("goal_id = ? AND user_id = ?", goal.ID, goal.UserID).
			Scan(&balance).Error; err != nil {
			return err
		}

		status := "active"
		if goal.TargetAmount > 0 && balance >= goal.TargetAmount {
			status = "completed"
		}

		return tx.Model(&existing).Updates(map[string]interface{}{
			"name":          goal.Name,
			"category":      goal.Category,
			"target_amount": goal.TargetAmount,
			"deadline":      goal.Deadline,
			"monthly_plan":  goal.MonthlyPlan,
			"status":        status,
		}).Error
	})
}

func (r *GoalRepository) UpdateMonthlyPlan(goalID, userID uint64, monthlyPlan float64) error {
	res := r.db.Model(&models.SavingsGoal{}).
		Where("id = ? AND user_id = ?", goalID, userID).
		Update("monthly_plan", monthlyPlan)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GoalRepository) Delete(goalID, userID uint64) error {
	res := r.db.Where("id = ? AND user_id = ?", goalID, userID).Delete(&models.SavingsGoal{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *GoalRepository) SumAllSavedByUser(userID uint64) (float64, error) {
	var total float64
	err := r.db.Model(&models.SavingsTransaction{}).
		Select("COALESCE(SUM(amount), 0)").
		Where("user_id = ?", userID).
		Scan(&total).Error
	return total, err
}

func (r *GoalRepository) SumActiveMonthlyPlanByUser(userID uint64) (float64, error) {
	var total float64
	err := r.db.Model(&models.SavingsGoal{}).
		Select("COALESCE(SUM(monthly_plan), 0)").
		Where("user_id = ? AND status = ?", userID, "active").
		Scan(&total).Error
	return total, err
}
