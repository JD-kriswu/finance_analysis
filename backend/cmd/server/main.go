package main

import (
	"fmt"
	"log"

	"github.com/yourorg/finance-backend/internal/api"
	"github.com/yourorg/finance-backend/internal/config"
	"github.com/yourorg/finance-backend/internal/storage"
	"github.com/yourorg/finance-backend/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	if err := logger.InitLogger(cfg.Logging.Level, cfg.Logging.File); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Log.Info("Starting finance-backend service")

	// Initialize database
	if err := storage.InitDatabase(cfg.Database.Type, cfg.Database.SQLitePath); err != nil {
		logger.Log.Fatal("Failed to initialize database", zap.Error(err))
	}
	logger.Log.Info("Database initialized successfully")

	// Setup router
	router := api.SetupRouter(cfg.Server.CORS.AllowedOrigins, cfg.JWT.Secret)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	logger.Log.Info("Server starting", zap.String("address", addr))

	if err := router.Run(addr); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
