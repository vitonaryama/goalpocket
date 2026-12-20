package controllers

import (
	"net/http"
	"time"

	"goalpocket-backend/config"
	"goalpocket-backend/database"
	"goalpocket-backend/utils"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
	cfg *config.Config
}

func NewHealthController(cfg *config.Config) *HealthController {
	return &HealthController{cfg: cfg}
}

func (h *HealthController) Check(c *gin.Context) {
	dbStatus := database.CheckStatus()

	utils.SuccessResponse(c, http.StatusOK, "GoalPocket API berjalan dengan baik", gin.H{
		"service":   h.cfg.AppName,
		"status":    "ok",
		"env":       h.cfg.AppEnv,
		"database":  dbStatus,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}
