package main

import (
	"fmt"
	"os"

	"github.com/gatien-lamulle/saas-api-production-ready/internal/config"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/delivery"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/domain"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/pkg/database"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/pkg/logger"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/pkg/security"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/repository"
	"github.com/gatien-lamulle/saas-api-production-ready/internal/usecase"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize Logger
	logger.InitLogger(cfg.App.Env)
	defer logger.Sync()

	logger.Info("Starting application",
		zap.String("name", cfg.App.Name),
		zap.String("env", cfg.App.Env),
		zap.String("port", cfg.App.Port),
	)

	// 3. Initialize Database
	db, err := database.NewPostgresDB(&cfg.Postgres)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Database connected")

	// Auto Migration
	err = db.AutoMigrate(&domain.User{})
	if err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}
	logger.Info("Migrations completed")

	// 3.1 Seed Admin User
	var admin domain.User
	if err := db.Where("email = ?", "admin@example.com").First(&admin).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("adminpassword123"), bcrypt.DefaultCost)
		admin = domain.User{
			Email:    "admin@example.com",
			Password: string(hashedPassword),
			Role:     domain.RoleAdmin,
		}
		db.Create(&admin)
		logger.Info("Admin user seeded", zap.String("email", admin.Email))
	}

	// 4. Initialize Redis
	redisClient, err := database.NewRedisClient(&cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to redis", zap.Error(err))
	}
	logger.Info("Redis connected")

	// 5. Initialize Components (Clean Architecture)
	jwtService := security.NewJWTService(&cfg.JWT)
	userRepo := repository.NewPostgresUserRepository(db)
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtService, redisClient)

	// 6. Initialize Handlers
	authHandler := delivery.NewAuthHandler(authUsecase)
	userHandler := delivery.NewUserHandler(userRepo)

	// 7. Setup Router
	router := delivery.SetupRouter(authHandler, userHandler, jwtService, redisClient)

	// 8. Start Server
	logger.Info("Server starting on port " + cfg.App.Port)
	if err := router.Run(":" + cfg.App.Port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
