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

type TransactionController struct {
	txService *services.TransactionService
}

func NewTransactionController(txService *services.TransactionService) *TransactionController {
	return &TransactionController{txService: txService}
}

type createDepositRequest struct {
	Amount          float64 `json:"amount" binding:"required,gt=0"`
	TransactionDate string  `json:"transaction_date"`
	Note            *string `json:"note" binding:"omitempty,max=255"`
}

func (ctrl *TransactionController) AddDeposit(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req createDepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Nominal setoran tidak valid (harus lebih dari 0)", err.Error())
		return
	}

	txDate := time.Now()
	if strings.TrimSpace(req.TransactionDate) != "" {
		parsed, err := utils.ParseDate(req.TransactionDate)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "Format tanggal setoran harus YYYY-MM-DD", nil)
			return
		}
		txDate = parsed
	}

	result, err := ctrl.txService.AddDeposit(goalID, userID, req.Amount, txDate, req.Note)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mencatat setoran tabungan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Tabungan berhasil dicatat", result)
}

func (ctrl *TransactionController) GetHistory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	result, err := ctrl.txService.GetHistory(goalID, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil riwayat tabungan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Riwayat tabungan berhasil diambil", result)
}

func (ctrl *TransactionController) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}
	txID, ok := parseUintParam(c, "txId")
	if !ok {
		return
	}

	goal, err := ctrl.txService.DeleteTransaction(txID, goalID, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Transaksi tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus transaksi", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Transaksi berhasil dihapus", goal)
}
