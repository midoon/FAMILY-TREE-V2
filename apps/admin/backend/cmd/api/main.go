package main

import (
	"family-tree-backend/internal/config"
	"family-tree-backend/internal/handler"
	"family-tree-backend/internal/service"
	"log"
	"net/http"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler.New(service.New(db), cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API admin di http://%s", cfg.Addr)
	log.Fatal(srv.ListenAndServe())
}
