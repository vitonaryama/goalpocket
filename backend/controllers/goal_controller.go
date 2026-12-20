package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"goalpocket-backend/middleware"
	"goalpocket-backend/repositories"
	"goalpocket-backend/services"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

type GoalController struct {
	goalService *services.GoalService
}

func NewGoalController(goalService *services.GoalService) *GoalController {
	return &GoalController{goalService: goalService}
}

type createGoalRequest struct {
	Name           string  `json:"name" binding:"required,min=1,max=100"`
	TargetAmount   float64 `json:"target_amount" binding:"required,gt=0"`
	InitialBalance float64 `json:"initial_balance" binding:"gte=0"`
	Deadline       string  `json:"deadline" binding:"required"`
	Category       string  `json:"category" binding:"required,oneof=elektronik pendidikan lainnya"`
}

type updateGoalRequest struct {
	Name         string  `json:"name" binding:"required,min=1,max=100"`
	TargetAmount float64 `json:"target_amount" binding:"required,gt=0"`
	Deadline     string  `json:"deadline" binding:"required"`
	Category     string  `json:"category" binding:"required,oneof=elektronik pendidikan lainnya"`
}

type updatePlanRequest struct {
	MonthlyPlan float64 `json:"monthly_plan" binding:"required,gt=0"`
}

func parseUintParam(c *gin.Context, name string) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Parameter ID tidak valid", nil)
		return 0, false
	}
	return id, true
}

func (ctrl *GoalController) Dashboard(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	data, err := ctrl.goalService.GetDashboard(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil data beranda", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Data beranda berhasil diambil", data)
}

func (ctrl *GoalController) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var req createGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data target tabungan tidak valid", err.Error())
		return
	}

	deadline, err := utils.ParseDate(req.Deadline)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Format tanggal tenggat waktu harus YYYY-MM-DD", nil)
		return
	}

	goal, err := ctrl.goalService.Create(userID, req.Name, req.Category, req.TargetAmount, req.InitialBalance, deadline)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat target tabungan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Target tabungan berhasil dibuat", goal)
}

func (ctrl *GoalController) List(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	status := c.Query("status")
	goals, err := ctrl.goalService.List(userID, status)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil daftar target", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Daftar target berhasil diambil", goals)
}

func (ctrl *GoalController) GetDetail(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	goal, err := ctrl.goalService.GetDetail(goalID, userID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil detail target", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Detail target berhasil diambil", goal)
}

func (ctrl *GoalController) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req updateGoalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data pembaruan target tidak valid", err.Error())
		return
	}

	deadline, err := utils.ParseDate(req.Deadline)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Format tanggal tenggat waktu harus YYYY-MM-DD", nil)
		return
	}

	goal, err := ctrl.goalService.Update(goalID, userID, req.Name, req.Category, req.TargetAmount, deadline)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memperbarui target", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Target tabungan berhasil diperbarui", goal)
}

func (ctrl *GoalController) UpdatePlan(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	var req updatePlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Nominal rencana tabungan bulanan harus lebih dari 0", err.Error())
		return
	}

	goal, err := ctrl.goalService.UpdatePlan(goalID, userID, req.MonthlyPlan)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memperbarui rencana tabungan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Rencana tabungan berhasil diterapkan", goal)
}

func (ctrl *GoalController) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	goalID, ok := parseUintParam(c, "id")
	if !ok {
		return
	}

	if err := ctrl.goalService.Delete(goalID, userID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Target tabungan tidak ditemukan", nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menghapus target tabungan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Target tabungan berhasil dihapus", nil)
}
