// internal/service/auth_service.go
package service

import (
	"log"
	"net/mail"
	"time"

	"github.com/anupamavm/GoLangOps/internal/models"
	"github.com/anupamavm/GoLangOps/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Claims struct {
    UserID uint   `json:"user_id"`
    Email  string `json:"email"`
    jwt.RegisteredClaims
}

type AuthService struct {
    repo      *repository.UserRepository
    jwtSecret []byte
}

func NewAuthService(repo *repository.UserRepository, jwtSecret []byte) *AuthService {
    return &AuthService{
        repo:      repo,
        jwtSecret: jwtSecret,
    }
}

// Signup registers a new user
func (s *AuthService) Signup(name, email, password string) (*models.User, error) {
    // Validation
    if err := s.validateSignup(name, email, password); err != nil {
        return nil, err
    }

    // Check if user exists
    _, err := s.repo.GetByEmail(email)
    if err == nil {
        return nil, ErrEmailAlreadyExists // Custom error
    }
    if err != gorm.ErrRecordNotFound {
        log.Printf("Repository error: %v", err)
        return nil, ErrInternalServer
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        log.Printf("Password hashing error: %v", err)
        return nil, ErrInternalServer
    }

    // Create user
    user := &models.User{
        Name:         name,
        Email:        email,
        PasswordHash: string(hashedPassword),
    }

    if err := s.repo.Create(user); err != nil {
        log.Printf("User creation error: %v", err)
        return nil, ErrInternalServer
    }

    return user, nil
}

// Login authenticates user and returns JWT token
func (s *AuthService) Login(email, password string) (string, error) {
    // Fetch user
    user, err := s.repo.GetByEmail(email)
    if err == gorm.ErrRecordNotFound {
        return "", ErrInvalidCredentials
    }
    if err != nil {
        log.Printf("Repository error: %v", err)
        return "", ErrInternalServer
    }

    // Verify password
    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
        return "", ErrInvalidCredentials
    }

    // Generate JWT
    token := s.generateToken(user)
    return token, nil
}

// Validation methods
func (s *AuthService) validateSignup(name, email, password string) error {
    if name == "" || email == "" || password == "" {
        return ErrMissingFields
    }

    if _, err := mail.ParseAddress(email); err != nil {
        return ErrInvalidEmail
    }

    if len(password) < 8 {
        return ErrWeakPassword
    }

    return nil
}

// Token generation
func (s *AuthService) generateToken(user *models.User) string {
    claims := Claims{
        UserID: user.ID,
        Email:  user.Email,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "golangops",
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, _ := token.SignedString(s.jwtSecret)
    return tokenString
}