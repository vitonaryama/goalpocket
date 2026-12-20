package controllers

import (
	"errors"
	"net/http"

	"goalpocket-backend/middleware"
	"goalpocket-backend/services"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService *services.UserService
}

func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

type updateProfileRequest struct {
	Name  string `json:"name" binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email,max=150"`
}

type updateReminderRequest struct {
	IsEnabled    bool    `json:"is_enabled"`
	Frequency    string  `json:"frequency" binding:"required,oneof=daily weekly monthly"`
	ReminderTime *string `json:"reminder_time"`
}

func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	user, err := ctrl.userService.GetProfile(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Pengguna tidak ditemukan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Profil berhasil diambil", user)
}

func (ctrl *UserController) UpdateProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data profil tidak valid", err.Error())
		return
	}

	user, err := ctrl.userService.UpdateProfile(userID, req.Name, req.Email)
	if err != nil {
		if errors.Is(err, services.ErrEmailExists) {
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memperbarui profil", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Profil berhasil diperbarui", user)
}

func (ctrl *UserController) GetReminder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	rem, err := ctrl.userService.GetReminder(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal mengambil pengaturan pengingat", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Pengaturan pengingat berhasil diambil", rem)
}

func (ctrl *UserController) UpdateReminder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	var req updateReminderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Pengaturan pengingat tidak valid", err.Error())
		return
	}

	rem, err := ctrl.userService.UpdateReminder(userID, req.IsEnabled, req.Frequency, req.ReminderTime)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal menyimpan pengaturan pengingat", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Pengaturan pengingat berhasil disimpan", rem)
}
