package services

import (
	"errors"
	"time"

	"goalpocket-backend/models"
	"goalpocket-backend/repositories"
	"goalpocket-backend/utils"
)

type FinancialAnalysisResponse struct {
	RecordID              *uint64 `json:"record_id,omitempty"`
	RecordMonth           string  `json:"record_month"`
	MonthlyIncome         float64 `json:"monthly_income"`
	MonthlyExpense        float64 `json:"monthly_expense"`
	DisposableIncome      float64 `json:"disposable_income"`
	RequiredMonthlySaving float64 `json:"required_monthly_saving"`
	SelectedGoalID        *uint64 `json:"selected_goal_id"`
	Status                string  `json:"status"`
	StatusLabel           string  `json:"status_label"`
	Description           string  `json:"description"`
}

type FinancialService struct {
	finRepo  *repositories.FinancialRepository
	goalRepo *repositories.GoalRepository
}

func NewFinancialService(finRepo *repositories.FinancialRepository, goalRepo *repositories.GoalRepository) *FinancialService {
	return &FinancialService{
		finRepo:  finRepo,
		goalRepo: goalRepo,
	}
}

func (s *FinancialService) computeRequiredSaving(userID uint64, selectedGoalID *uint64) (float64, error) {
	if selectedGoalID != nil {
		goal, err := s.goalRepo.FindByIDAndUser(*selectedGoalID, userID)
		if err != nil {
			return 0, err
		}
		return goal.MonthlyPlan, nil
	}
	return s.goalRepo.SumActiveMonthlyPlanByUser(userID)
}

func (s *FinancialService) buildResponse(rec *models.FinancialRecord, required float64) *FinancialAnalysisResponse {
	disposable, status, label, desc := utils.EvaluateFinancialAnalysis(rec.MonthlyIncome, rec.MonthlyExpense, required)
	var recID *uint64
	if rec.ID > 0 {
		id := rec.ID
		recID = &id
	}
	return &FinancialAnalysisResponse{
		RecordID:              recID,
		RecordMonth:           rec.RecordMonth.Format("2006-01-02"),
		MonthlyIncome:         rec.MonthlyIncome,
		MonthlyExpense:        rec.MonthlyExpense,
		DisposableIncome:      disposable,
		RequiredMonthlySaving: required,
		SelectedGoalID:        rec.SelectedGoalID,
		Status:                status,
		StatusLabel:           label,
		Description:           desc,
	}
}

func (s *FinancialService) GetAnalysis(userID uint64) (*FinancialAnalysisResponse, error) {
	rec, err := s.finRepo.FindLatestByUser(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			month := utils.FirstDayOfMonth(time.Now())
			empty := &models.FinancialRecord{
				UserID:      userID,
				RecordMonth: month,
			}
			required, err := s.computeRequiredSaving(userID, nil)
			if err != nil {
				return nil, err
			}
			return s.buildResponse(empty, required), nil
		}
		return nil, err
	}

	required, err := s.computeRequiredSaving(userID, rec.SelectedGoalID)
	if err != nil {
		return nil, err
	}
	return s.buildResponse(rec, required), nil
}

func (s *FinancialService) SaveAnalysis(userID uint64, month time.Time, income, expense float64, selectedGoalID *uint64) (*FinancialAnalysisResponse, error) {
	required, err := s.computeRequiredSaving(userID, selectedGoalID)
	if err != nil {
		return nil, err
	}

	recordMonth := utils.FirstDayOfMonth(month)
	rec := &models.FinancialRecord{
		UserID:         userID,
		RecordMonth:    recordMonth,
		MonthlyIncome:  income,
		MonthlyExpense: expense,
		SelectedGoalID: selectedGoalID,
	}

	if err := s.finRepo.Upsert(rec); err != nil {
		return nil, err
	}

	saved, err := s.finRepo.FindByUserAndMonth(userID, recordMonth)
	if err != nil {
		return nil, err
	}
	return s.buildResponse(saved, required), nil
}

func (s *FinancialService) GetHistory(userID uint64) ([]FinancialAnalysisResponse, error) {
	recs, err := s.finRepo.FindAllByUser(userID)
	if err != nil {
		return nil, err
	}

	result := make([]FinancialAnalysisResponse, 0, len(recs))
	for i := range recs {
		required, err := s.computeRequiredSaving(userID, recs[i].SelectedGoalID)
		if err != nil {
			required = 0
		}
		result = append(result, *s.buildResponse(&recs[i], required))
	}
	return result, nil
}

func (s *FinancialService) UpdateRecord(recordID, userID uint64, income, expense float64, selectedGoalID *uint64) (*FinancialAnalysisResponse, error) {
	existing, err := s.finRepo.FindByIDAndUser(recordID, userID)
	if err != nil {
		return nil, err
	}

	required, err := s.computeRequiredSaving(userID, selectedGoalID)
	if err != nil {
		return nil, err
	}

	existing.MonthlyIncome = income
	existing.MonthlyExpense = expense
	existing.SelectedGoalID = selectedGoalID

	if err := s.finRepo.Update(existing); err != nil {
		return nil, err
	}
	return s.buildResponse(existing, required), nil
}
