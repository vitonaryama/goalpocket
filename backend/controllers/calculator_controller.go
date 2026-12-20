package controllers

import (
	"net/http"
	"strings"

	"goalpocket-backend/services"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

type CalculatorController struct {
	calcService *services.CalculatorService
}

func NewCalculatorController(calcService *services.CalculatorService) *CalculatorController {
	return &CalculatorController{calcService: calcService}
}

type recommendationRequest struct {
	TargetAmount    float64 `json:"target_amount" binding:"required,gt=0"`
	CurrentBalance  float64 `json:"current_balance" binding:"gte=0"`
	Deadline        string  `json:"deadline"`
	RemainingMonths int     `json:"remaining_months"`
}

type simulationRequest struct {
	RemainingAmount        float64 `json:"remaining_amount" binding:"gte=0"`
	InitialMonthlyPlan     float64 `json:"initial_monthly_plan" binding:"gte=0"`
	SimulatedMonthlyAmount float64 `json:"simulated_monthly_amount" binding:"required,gt=0"`
}

func (ctrl *CalculatorController) Recommendation(c *gin.Context) {
	var req recommendationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Input kalkulator tidak valid", err.Error())
		return
	}

	if strings.TrimSpace(req.Deadline) != "" {
		deadline, err := utils.ParseDate(req.Deadline)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Format tanggal tenggat waktu harus YYYY-MM-DD", nil)
			return
		}
		result := ctrl.calcService.CalculateRecommendationByDeadline(req.TargetAmount, req.CurrentBalance, deadline)
		utils.SuccessResponse(c, http.StatusOK, "Perhitungan berhasil", result)
		return
	}

	if req.RemainingMonths < 1 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Isi tenggat waktu (deadline) atau jumlah bulan tersisa minimal 1", nil)
		return
	}

	result := ctrl.calcService.CalculateRecommendation(req.TargetAmount, req.CurrentBalance, req.RemainingMonths)
	utils.SuccessResponse(c, http.StatusOK, "Perhitungan berhasil", result)
}

func (ctrl *CalculatorController) Simulation(c *gin.Context) {
	var req simulationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Input simulasi tidak valid", err.Error())
		return
	}

	result := ctrl.calcService.CalculateSimulation(req.RemainingAmount, req.InitialMonthlyPlan, req.SimulatedMonthlyAmount)
	utils.SuccessResponse(c, http.StatusOK, "Simulasi berhasil", result)
}
