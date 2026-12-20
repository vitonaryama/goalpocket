package repositories

import (
	"errors"

	"goalpocket-backend/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// CreateDepositInTx menyimpan setoran baru dan memperbarui status target secara atomik.
// Menggunakan row lock (FOR UPDATE) pada savings_goals untuk menjaga konsistensi saldo & status.
func (r *TransactionRepository) CreateDepositInTx(txRecord *models.SavingsTransaction) (*models.SavingsGoal, float64, error) {
	var goal models.SavingsGoal
	var newBalance float64

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", txRecord.GoalID, txRecord.UserID).
			First(&goal).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		if err := tx.Create(txRecord).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.SavingsTransaction{}).
			Select("COALESCE(SUM(amount), 0)").
			Where("goal_id = ? AND user_id = ?", goal.ID, txRecord.UserID).
			Scan(&newBalance).Error; err != nil {
			return err
		}

		newStatus := "active"
		if goal.TargetAmount > 0 && newBalance >= goal.TargetAmount {
			newStatus = "completed"
		}
		if goal.Status != newStatus {
			if err := tx.Model(&goal).Update("status", newStatus).Error; err != nil {
				return err
			}
			goal.Status = newStatus
		}
		goal.CurrentBalance = newBalance
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return &goal, newBalance, nil
}

// FindByGoalAndUser mengambil seluruh riwayat setoran target milik pengguna.
func (r *TransactionRepository) FindByGoalAndUser(goalID, userID uint64) (*models.SavingsGoal, []models.SavingsTransaction, float64, error) {
	var goal models.SavingsGoal
	if err := r.db.Where("id = ? AND user_id = ?", goalID, userID).First(&goal).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, 0, ErrNotFound
		}
		return nil, nil, 0, err
	}

	var txs []models.SavingsTransaction
	if err := r.db.Where("goal_id = ? AND user_id = ?", goalID, userID).
		Order("transaction_date DESC, id DESC").
		Find(&txs).Error; err != nil {
		return nil, nil, 0, err
	}

	var total float64
	for _, t := range txs {
		total += t.Amount
	}
	goal.CurrentBalance = total
	return &goal, txs, total, nil
}

// DeleteInTx menghapus transaksi dan menghitung ulang status target secara atomik.
func (r *TransactionRepository) DeleteInTx(txID, goalID, userID uint64) (*models.SavingsGoal, float64, error) {
	var goal models.SavingsGoal
	var newBalance float64

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", goalID, userID).
			First(&goal).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}

		res := tx.Where("id = ? AND goal_id = ? AND user_id = ?", txID, goalID, userID).
			Delete(&models.SavingsTransaction{})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		if err := tx.Model(&models.SavingsTransaction{}).
			Select("COALESCE(SUM(amount), 0)").
			Where("goal_id = ? AND user_id = ?", goal.ID, userID).
			Scan(&newBalance).Error; err != nil {
			return err
		}

		newStatus := "active"
		if goal.TargetAmount > 0 && newBalance >= goal.TargetAmount {
			newStatus = "completed"
		}
		if goal.Status != newStatus {
			if err := tx.Model(&goal).Update("status", newStatus).Error; err != nil {
				return err
			}
			goal.Status = newStatus
		}
		goal.CurrentBalance = newBalance
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return &goal, newBalance, nil
}
