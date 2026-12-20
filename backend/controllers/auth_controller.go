package controllers

import (
	"errors"
	"net/http"
	"time"

	"goalpocket-backend/middleware"
	"goalpocket-backend/services"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthController struct {
	authService *services.AuthService
}

func NewAuthController(authService *services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

type registerRequest struct {
	Name                 string `json:"name" binding:"required,min=2,max=100"`
	Email                string `json:"email" binding:"required,email,max=150"`
	Password             string `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (ctrl *AuthController) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Data registrasi tidak valid", err.Error())
		return
	}

	result, err := ctrl.authService.Register(req.Name, req.Email, req.Password, req.PasswordConfirmation)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrPasswordMismatch):
			utils.ErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
		case errors.Is(err, services.ErrEmailExists):
			utils.ErrorResponse(c, http.StatusConflict, err.Error(), nil)
		default:
			utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal membuat akun", nil)
		}
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Akun berhasil dibuat", result)
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Email dan password wajib diisi dengan format yang benar", err.Error())
		return
	}

	result, err := ctrl.authService.Login(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			utils.ErrorResponse(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, "Gagal memproses login", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Login berhasil", result)
}

func (ctrl *AuthController) Logout(c *gin.Context) {
	if rawVal, exists := c.Get("rawToken"); exists {
		if rawToken, ok := rawVal.(string); ok {
			exp := time.Now().Add(24 * time.Hour)
			if expVal, okExp := c.Get("tokenExpiresAt"); okExp {
				if nd, okNd := expVal.(*jwt.NumericDate); okNd && nd != nil {
					exp = nd.Time
				}
			}
			utils.RevokeToken(rawToken, exp)
		}
	}
	utils.SuccessResponse(c, http.StatusOK, "Logout berhasil. Token telah dinonaktifkan.", nil)
}

func (ctrl *AuthController) Me(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", nil)
		return
	}

	user, err := ctrl.authService.GetMe(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Pengguna tidak ditemukan", nil)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Data pengguna berhasil diambil", user)
}
