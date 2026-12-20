package services

import (
	"time"

	"goalpocket-backend/models"
	"goalpocket-backend/repositories"
	"goalpocket-backend/utils"
)

type TransactionItemResponse struct {
	ID              uint64  `json:"id"`
	GoalID          uint64  `json:"goal_id"`
	Amount          float64 `json:"amount"`
	TransactionDate string  `json:"transaction_date"`
	Note            *string `json:"note"`
	SourceType      string  `json:"source_type"`
	CreatedAt       string  `json:"created_at"`
}

type DepositResponse struct {
	Transaction TransactionItemResponse `json:"transaction"`
	GoalBalance struct {
		CurrentBalance  float64 `json:"current_balance"`
		RemainingAmount float64 `json:"remaining_amount"`
		ProgressPercent int     `json:"progress_percent"`
		Status          string  `json:"status"`
	} `json:"goal_balance"`
}

type TransactionHistoryResponse struct {
	GoalID         uint64                    `json:"goal_id"`
	GoalName       string                    `json:"goal_name"`
	TotalCollected float64                   `json:"total_collected"`
	Transactions   []TransactionItemResponse `json:"transactions"`
}

type TransactionService struct {
	txRepo *repositories.TransactionRepository
}

func NewTransactionService(txRepo *repositories.TransactionRepository) *TransactionService {
	return &TransactionService{txRepo: txRepo}
}

func (s *TransactionService) AddDeposit(goalID, userID uint64, amount float64, txDate time.Time, note *string) (*DepositResponse, error) {
	txRecord := &models.SavingsTransaction{
		GoalID:          goalID,
		UserID:          userID,
		Amount:          amount,
		TransactionDate: txDate,
		Note:            note,
		SourceType:      "deposit",
	}

	goal, newBalance, err := s.txRepo.CreateDepositInTx(txRecord)
	if err != nil {
		return nil, err
	}

	resp := &DepositResponse{
		Transaction: TransactionItemResponse{
			ID:              txRecord.ID,
			GoalID:          txRecord.GoalID,
			Amount:          txRecord.Amount,
			TransactionDate: txRecord.TransactionDate.Format("2006-01-02"),
			Note:            txRecord.Note,
			SourceType:      txRecord.SourceType,
			CreatedAt:       txRecord.CreatedAt.Format(time.RFC3339),
		},
	}
	resp.GoalBalance.CurrentBalance = newBalance
	resp.GoalBalance.RemainingAmount = utils.RemainingAmount(goal.TargetAmount, newBalance)
	resp.GoalBalance.ProgressPercent = utils.ProgressPercent(goal.TargetAmount, newBalance)
	resp.GoalBalance.Status = goal.Status
	return resp, nil
}

func (s *TransactionService) GetHistory(goalID, userID uint64) (*TransactionHistoryResponse, error) {
	goal, txs, total, err := s.txRepo.FindByGoalAndUser(goalID, userID)
	if err != nil {
		return nil, err
	}

	items := make([]TransactionItemResponse, 0, len(txs))
	for _, t := range txs {
		items = append(items, TransactionItemResponse{
			ID:              t.ID,
			GoalID:          t.GoalID,
			Amount:          t.Amount,
			TransactionDate: t.TransactionDate.Format("2006-01-02"),
			Note:            t.Note,
			SourceType:      t.SourceType,
			CreatedAt:       t.CreatedAt.Format(time.RFC3339),
		})
	}

	return &TransactionHistoryResponse{
		GoalID:         goal.ID,
		GoalName:       goal.Name,
		TotalCollected: total,
		Transactions:   items,
	}, nil
}

func (s *TransactionService) DeleteTransaction(txID, goalID, userID uint64) (*GoalResponse, error) {
	goal, _, err := s.txRepo.DeleteInTx(txID, goalID, userID)
	if err != nil {
		return nil, err
	}
	resp := toGoalResponse(goal)
	return &resp, nil
}
