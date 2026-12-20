package services

import (
	"fmt"
	"time"

	"goalpocket-backend/models"
	"goalpocket-backend/repositories"
	"goalpocket-backend/utils"
)

type GoalResponse struct {
	ID              uint64  `json:"id"`
	Name            string  `json:"name"`
	Category        string  `json:"category"`
	TargetAmount    float64 `json:"target_amount"`
	CurrentBalance  float64 `json:"current_balance"`
	RemainingAmount float64 `json:"remaining_amount"`
	ProgressPercent int     `json:"progress_percent"`
	MonthlyPlan     float64 `json:"monthly_plan"`
	Deadline        string  `json:"deadline"`
	PredictedDate   string  `json:"predicted_date"`
	EstimatedMonths int     `json:"estimated_months"`
	IsOverdue       bool    `json:"is_overdue"`
	DisplayStatus   string  `json:"display_status"`
	Status          string  `json:"status"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type SavingTip struct {
	MonthlyAmount   float64 `json:"monthly_amount"`
	RemainingMonths int     `json:"remaining_months"`
	Text            string  `json:"text"`
}

type DashboardResponse struct {
	TotalSaved       float64       `json:"total_saved"`
	ActiveGoalsCount int           `json:"active_goals_count"`
	FeaturedGoal     *GoalResponse `json:"featured_goal"`
	SavingTip        *SavingTip    `json:"saving_tip"`
}

type GoalService struct {
	goalRepo *repositories.GoalRepository
}

func NewGoalService(goalRepo *repositories.GoalRepository) *GoalService {
	return &GoalService{goalRepo: goalRepo}
}

func toGoalResponse(g *models.SavingsGoal) GoalResponse {
	now := time.Now()
	remaining := utils.RemainingAmount(g.TargetAmount, g.CurrentBalance)
	progress := utils.ProgressPercent(g.TargetAmount, g.CurrentBalance)
	estimatedMonths, predictedDate := utils.PredictAchievementDate(now, remaining, g.MonthlyPlan)
	isOverdue := remaining > 0 && utils.DaysBetween(now, g.Deadline) < 0
	displayStatus := g.Status
	if remaining <= 0 {
		displayStatus = "completed"
	} else if isOverdue {
		displayStatus = "overdue"
	}

	return GoalResponse{
		ID:              g.ID,
		Name:            g.Name,
		Category:        g.Category,
		TargetAmount:    g.TargetAmount,
		CurrentBalance:  g.CurrentBalance,
		RemainingAmount: remaining,
		ProgressPercent: progress,
		MonthlyPlan:     g.MonthlyPlan,
		Deadline:        g.Deadline.Format("2006-01-02"),
		PredictedDate:   predictedDate,
		EstimatedMonths: estimatedMonths,
		IsOverdue:       isOverdue,
		DisplayStatus:   displayStatus,
		Status:          g.Status,
		CreatedAt:       g.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       g.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *GoalService) Create(userID uint64, name, category string, targetAmount, initialBalance float64, deadline time.Time) (*GoalResponse, error) {
	now := time.Now()
	months := utils.MonthsBetween(now, deadline)
	_, monthlyPlan, _ := utils.CalculateMonthlyRecommendation(targetAmount, initialBalance, months)

	goal := &models.SavingsGoal{
		UserID:       userID,
		Name:         name,
		Category:     category,
		TargetAmount: targetAmount,
		MonthlyPlan:  monthlyPlan,
		Deadline:     deadline,
	}

	if err := s.goalRepo.Create(goal, initialBalance, now); err != nil {
		return nil, err
	}

	resp := toGoalResponse(goal)
	return &resp, nil
}

func (s *GoalService) List(userID uint64, status string) ([]GoalResponse, error) {
	goals, err := s.goalRepo.FindAllByUser(userID, status)
	if err != nil {
		return nil, err
	}
	result := make([]GoalResponse, 0, len(goals))
	for i := range goals {
		result = append(result, toGoalResponse(&goals[i]))
	}
	return result, nil
}

func (s *GoalService) GetDetail(goalID, userID uint64) (*GoalResponse, error) {
	goal, err := s.goalRepo.FindByIDAndUser(goalID, userID)
	if err != nil {
		return nil, err
	}
	resp := toGoalResponse(goal)
	return &resp, nil
}

func (s *GoalService) Update(goalID, userID uint64, name, category string, targetAmount float64, deadline time.Time) (*GoalResponse, error) {
	goal, err := s.goalRepo.FindByIDAndUser(goalID, userID)
	if err != nil {
		return nil, err
	}

	goal.Name = name
	goal.Category = category
	goal.TargetAmount = targetAmount
	goal.Deadline = deadline

	months := utils.MonthsBetween(time.Now(), deadline)
	_, monthlyPlan, _ := utils.CalculateMonthlyRecommendation(targetAmount, goal.CurrentBalance, months)
	goal.MonthlyPlan = monthlyPlan

	if err := s.goalRepo.Update(goal); err != nil {
		return nil, err
	}

	updated, err := s.goalRepo.FindByIDAndUser(goalID, userID)
	if err != nil {
		return nil, err
	}
	resp := toGoalResponse(updated)
	return &resp, nil
}

func (s *GoalService) UpdatePlan(goalID, userID uint64, monthlyPlan float64) (*GoalResponse, error) {
	if err := s.goalRepo.UpdateMonthlyPlan(goalID, userID, monthlyPlan); err != nil {
		return nil, err
	}
	updated, err := s.goalRepo.FindByIDAndUser(goalID, userID)
	if err != nil {
		return nil, err
	}
	resp := toGoalResponse(updated)
	return &resp, nil
}

func (s *GoalService) Delete(goalID, userID uint64) error {
	return s.goalRepo.Delete(goalID, userID)
}

func (s *GoalService) GetDashboard(userID uint64) (*DashboardResponse, error) {
	totalSaved, err := s.goalRepo.SumAllSavedByUser(userID)
	if err != nil {
		return nil, err
	}

	goals, err := s.goalRepo.FindAllByUser(userID, "")
	if err != nil {
		return nil, err
	}

	activeCount := 0
	var featured *models.SavingsGoal
	for i := range goals {
		if goals[i].Status == "active" {
			activeCount++
			if featured == nil {
				featured = &goals[i]
			}
		}
	}
	if featured == nil && len(goals) > 0 {
		featured = &goals[0]
	}

	resp := &DashboardResponse{
		TotalSaved:       totalSaved,
		ActiveGoalsCount: activeCount,
	}

	if featured != nil {
		fg := toGoalResponse(featured)
		resp.FeaturedGoal = &fg
		if fg.RemainingAmount > 0 && fg.MonthlyPlan > 0 {
			resp.SavingTip = &SavingTip{
				MonthlyAmount:   fg.MonthlyPlan,
				RemainingMonths: fg.EstimatedMonths,
				Text: fmt.Sprintf(
					"Sisihkan %s per bulan untuk mencapai sisa target dalam %d bulan.",
					utils.FormatRupiah(fg.MonthlyPlan),
					fg.EstimatedMonths,
				),
			}
		}
	}

	return resp, nil
}
