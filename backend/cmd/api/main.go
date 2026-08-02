package main

import (
	"fmt"
	"log"

	"github.com/satya-platform/satya-backend/internal/config"
	httphandler "github.com/satya-platform/satya-backend/internal/handler/http"
	"github.com/satya-platform/satya-backend/internal/repository"
	"github.com/satya-platform/satya-backend/internal/usecase"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize PostgreSQL Connection
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL database: %v", err)
	}

	log.Println("Successfully connected to PostgreSQL Database.")

	// Repositories
	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	ticketRepo := repository.NewTicketRepository(db)
	checkinRepo := repository.NewCheckinRepository(db)

	// Usecases
	authUC := usecase.NewAuthUseCase(userRepo, cfg.JWTSecret)
	eventUC := usecase.NewEventUseCase(eventRepo, ticketRepo, cfg.HMACSecret)
	scanUC := usecase.NewScanUseCase(ticketRepo, checkinRepo, cfg.HMACSecret)

	// HTTP Handlers
	authH := httphandler.NewAuthHandler(authUC)
	eventH := httphandler.NewEventHandler(eventUC)
	scanH := httphandler.NewScanHandler(scanUC)

	// Router Setup
	router := httphandler.NewRouter(cfg, authH, eventH, scanH)
	engine := router.SetupRoutes()

	log.Printf("Starting Satya Core Backend HTTP Server on port :%s ...", cfg.AppPort)
	if err := engine.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
