package controllers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"goalpocket-backend/middleware"
	"goalpocket-backend/repositories"
	"goalpocket-backend/services"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

type FinancialController struct {
	finService *services.FinancialService
}

func NewFinancialController(finService *services.FinancialService) *FinancialController {
	return &FinancialController{finService: finService}
}

type saveFinancialRequest struct {
	RecordMonth    string  `json:"record_month"`
	MonthlyIncome  float64 `json:"monthly_income" binding:"gte=0"`
	MonthlyExpense float64 `json:"monthly_expense" binding:"gte=0"`
	SelectedGoalID *uint64 `json:"selected_goal_id"`
}

func (ctrl *FinancialController) GetAnalysis(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	result, err := ctrl.finService.GetAnalysis(userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target referensi tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil analisis keuangan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Analisis keuangan berhasil diambil", result)
}

func (ctrl *FinancialController) SaveAnalysis(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var req saveFinancialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data keuangan tidak valid (nominal tidak boleh negatif)", err.Error())
		return
	}

	month := time.Now()
	if strings.TrimSpace(req.RecordMonth) != "" {
		parsed, err := utils.ParseDate(req.RecordMonth)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Format record_month harus YYYY-MM-DD", nil)
			return
		}
		month = parsed
	}

	result, err := ctrl.finService.SaveAnalysis(userID, month, req.MonthlyIncome, req.MonthlyExpense, req.SelectedGoalID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target referensi tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menyimpan analisis keuangan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Analisis keuangan berhasil diperbarui", result)
}

func (ctrl *FinancialController) GetHistory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	result, err := ctrl.finService.GetHistory(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil riwayat data keuangan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Riwayat data keuangan berhasil diambil", result)
}

func (ctrl *FinancialController) UpdateRecord(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	recordID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req saveFinancialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data keuangan tidak valid", err.Error())
		return
	}

	result, err := ctrl.finService.UpdateRecord(recordID, userID, req.MonthlyIncome, req.MonthlyExpense, req.SelectedGoalID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Data keuangan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memperbarui data keuangan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Data keuangan berhasil diperbarui", result)
}
