// cmd/api/app.go
package main

import (
	"log"
	"os"

	"github.com/anupamavm/GoLangOps/internal/db"
	"github.com/anupamavm/GoLangOps/internal/handlers"
	"github.com/anupamavm/GoLangOps/internal/repository"
	"github.com/anupamavm/GoLangOps/internal/service"
	"gorm.io/gorm"
)

type App struct {
    DB             *gorm.DB
    JWTSecret      []byte
    
    // Repositories
    UserRepo       *repository.UserRepository
    
    // Services
    AuthService    *service.AuthService
    
    // Handlers
    AuthHandler    *handlers.AuthHandler
}

func NewApp() *App {
    // Get config from env
    jwtSecret := []byte(os.Getenv("JWT_SECRET"))
    if len(jwtSecret) == 0 {
        log.Fatal("JWT_SECRET environment variable is required")
    }

    // Initialize DB
    db.Init()

    // Initialize repositories
    userRepo := repository.NewUserRepository(db.DB)

    // Initialize services
    authService := service.NewAuthService(userRepo, jwtSecret)

    // Initialize handlers
    authHandler := handlers.NewAuthHandler(authService)

    return &App{
        DB:          db.DB,
        JWTSecret:   jwtSecret,
        UserRepo:    userRepo,
        AuthService: authService,
        AuthHandler: authHandler,
    }
}