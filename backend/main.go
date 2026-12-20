package main

import (
	"fmt"
	"log"

	"goalpocket-backend/config"
	"goalpocket-backend/database"
	"goalpocket-backend/middleware"
	"goalpocket-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Printf("Peringatan koneksi DB: %v", err)
		log.Println("Pastikan MySQL (XAMPP) aktif dan konfigurasi file backend/.env sudah benar.")
	} else {
		if err := database.Migrate(db); err != nil {
			log.Fatalf("Gagal migrasi database: %v", err)
		}
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery(), middleware.CORSMiddleware(cfg.CORSOrigin))

	routes.Setup(router, cfg, db)

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server %s berjalan di http://localhost%s", cfg.AppName, addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
