package services

import (
	"time"

	"goalpocket-backend/utils"
)

type CalculatorService struct{}

func NewCalculatorService() *CalculatorService {
	return &CalculatorService{}
}

type RecommendationResponse struct {
	RemainingAmount       float64 `json:"remaining_amount"`
	RemainingDays         int     `json:"remaining_days"`
	RemainingMonths       int     `json:"remaining_months"`
	MonthlyRecommendation float64 `json:"monthly_recommendation"`
	DailyRecommendation   float64 `json:"daily_recommendation"`
	IsAchieved            bool    `json:"is_achieved"`
	IsOverdue             bool    `json:"is_overdue"`
	StatusMessage         string  `json:"status_message"`
}

type SimulationResponse struct {
	InitialMonths   int    `json:"initial_months"`
	SimulatedMonths int    `json:"simulated_months"`
	MonthDiff       int    `json:"month_diff"`
	PredictedDate   string `json:"predicted_date"`
	ComparisonText  string `json:"comparison_text"`
}

func (s *CalculatorService) CalculateRecommendation(targetAmount, currentBalance float64, remainingMonths int) RecommendationResponse {
	remaining, monthly, daily := utils.CalculateMonthlyRecommendation(targetAmount, currentBalance, remainingMonths)
	isAchieved := remaining <= 0
	msg := ""
	if isAchieved {
		msg = "Target sudah tercapai! Kamu tidak perlu menambah setoran lagi."
	}
	return RecommendationResponse{
		RemainingAmount:       remaining,
		RemainingDays:         remainingMonths * 30,
		RemainingMonths:       remainingMonths,
		MonthlyRecommendation: monthly,
		DailyRecommendation:   daily,
		IsAchieved:            isAchieved,
		IsOverdue:             false,
		StatusMessage:         msg,
	}
}

func (s *CalculatorService) CalculateRecommendationByDeadline(targetAmount, currentBalance float64, deadline time.Time) RecommendationResponse {
	res := utils.CalculateRecommendationByDeadline(targetAmount, currentBalance, time.Now(), deadline)
	return RecommendationResponse{
		RemainingAmount:       res.RemainingAmount,
		RemainingDays:         res.RemainingDays,
		RemainingMonths:       res.RemainingMonths,
		MonthlyRecommendation: res.MonthlyRecommendation,
		DailyRecommendation:   res.DailyRecommendation,
		IsAchieved:            res.IsAchieved,
		IsOverdue:             res.IsOverdue,
		StatusMessage:         res.StatusMessage,
	}
}

func (s *CalculatorService) CalculateSimulation(remainingAmount, initialMonthly, simulatedMonthly float64) SimulationResponse {
	initM, simM, diff, text := utils.CalculateSimulation(remainingAmount, initialMonthly, simulatedMonthly)
	_, predictedDate := utils.PredictAchievementDate(time.Now(), remainingAmount, simulatedMonthly)
	return SimulationResponse{
		InitialMonths:   initM,
		SimulatedMonths: simM,
		MonthDiff:       diff,
		PredictedDate:   predictedDate,
		ComparisonText:  text,
	}
}
