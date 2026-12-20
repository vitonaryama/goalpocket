package main

import (
	"fmt"
	"log"

	"goalpocket-backend/config"
	"goalpocket-backend/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Gagal terhubung ke database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Gagal menjalankan migrasi: %v", err)
	}

	var tables []string
	if err := db.Raw("SHOW TABLES").Scan(&tables).Error; err != nil {
		log.Fatalf("Gagal membaca daftar tabel: %v", err)
	}

	fmt.Printf("\nDaftar tabel di database '%s':\n", cfg.DBName)
	for i, table := range tables {
		fmt.Printf("%d. %s\n", i+1, table)
	}
}
