package routes

import (
	"goalpocket-backend/config"
	"goalpocket-backend/controllers"
	"goalpocket-backend/middleware"
	"goalpocket-backend/repositories"
	"goalpocket-backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Setup(router *gin.Engine, cfg *config.Config, db *gorm.DB) {
	healthController := controllers.NewHealthController(cfg)

	api := router.Group("/api/v1")
	api.GET("/health", healthController.Check)

	if db == nil {
		return
	}

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	goalRepo := repositories.NewGoalRepository(db)
	txRepo := repositories.NewTransactionRepository(db)
	finRepo := repositories.NewFinancialRepository(db)
	reminderRepo := repositories.NewReminderRepository(db)

	// Services
	authService := services.NewAuthService(userRepo, cfg)
	userService := services.NewUserService(userRepo, reminderRepo)
	goalService := services.NewGoalService(goalRepo)
	txService := services.NewTransactionService(txRepo)
	calcService := services.NewCalculatorService()
	finService := services.NewFinancialService(finRepo, goalRepo)

	// Controllers
	authCtrl := controllers.NewAuthController(authService)
	userCtrl := controllers.NewUserController(userService)
	goalCtrl := controllers.NewGoalController(goalService)
	txCtrl := controllers.NewTransactionController(txService)
	calcCtrl := controllers.NewCalculatorController(calcService)
	finCtrl := controllers.NewFinancialController(finService)

	// Public Auth routes
	authPublic := api.Group("/auth")
	{
		authPublic.POST("/register", authCtrl.Register)
		authPublic.POST("/login", authCtrl.Login)
	}

	// Protected routes (wajib JWT Bearer token)
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Auth
		protected.POST("/auth/logout", authCtrl.Logout)
		protected.GET("/auth/me", authCtrl.Me)

		// Profile & Reminder
		protected.GET("/profile", userCtrl.GetProfile)
		protected.PUT("/profile", userCtrl.UpdateProfile)
		protected.GET("/profile/reminder", userCtrl.GetReminder)
		protected.PUT("/profile/reminder", userCtrl.UpdateReminder)

		// Dashboard
		protected.GET("/dashboard", goalCtrl.Dashboard)

		// Savings Goals
		protected.GET("/goals", goalCtrl.List)
		protected.POST("/goals", goalCtrl.Create)
		protected.GET("/goals/:id", goalCtrl.GetDetail)
		protected.PUT("/goals/:id", goalCtrl.Update)
		protected.PATCH("/goals/:id/plan", goalCtrl.UpdatePlan)
		protected.DELETE("/goals/:id", goalCtrl.Delete)

		// Savings Transactions
		protected.GET("/goals/:id/transactions", txCtrl.GetHistory)
		protected.POST("/goals/:id/transactions", txCtrl.AddDeposit)
		protected.DELETE("/goals/:id/transactions/:txId", txCtrl.Delete)

		// Calculator & Simulation
		protected.POST("/calculator/recommendation", calcCtrl.Recommendation)
		protected.POST("/simulation/calculate", calcCtrl.Simulation)

		// Financial Analysis & Records
		protected.GET("/financial-analysis", finCtrl.GetAnalysis)
		protected.PUT("/financial-analysis", finCtrl.SaveAnalysis)
		protected.GET("/financial-records", finCtrl.GetHistory)
		protected.POST("/financial-records", finCtrl.SaveAnalysis)
		protected.PUT("/financial-records/:id", finCtrl.UpdateRecord)
	}
}
