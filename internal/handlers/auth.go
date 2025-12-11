package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/anupamavm/GoLangOps/internal/db"
	"github.com/anupamavm/GoLangOps/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// JSON response helper
func jsonResponse(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// SignupRequest represents incoming signup JSON
type SignupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Signup handles user registration
func Signup(w http.ResponseWriter, r *http.Request) {
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, map[string]string{"error": "Invalid JSON"}, http.StatusBadRequest)
		return
	}

	if req.Name == "" || req.Email == "" || req.Password == "" {
		jsonResponse(w, map[string]string{"error": "All fields are required"}, http.StatusBadRequest)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "Failed to hash password"}, http.StatusInternalServerError)
		return
	}

	// Create user in DB using GORM
	user := models.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	if err := db.DB.Create(&user).Error; err != nil {
		jsonResponse(w, map[string]string{"error": "Failed to create user: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"message": "User created"}, http.StatusCreated)
}

// LoginRequest represents login JSON
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles user authentication
func Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonResponse(w, map[string]string{"error": "Invalid JSON"}, http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		jsonResponse(w, map[string]string{"error": "Email and password required"}, http.StatusBadRequest)
		return
	}

	// Fetch user from DB
	var user models.User
	if err := db.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		jsonResponse(w, map[string]string{"error": "Invalid credentials"}, http.StatusUnauthorized)
		return
	}

	// Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		jsonResponse(w, map[string]string{"error": "Invalid credentials"}, http.StatusUnauthorized)
		return
	}

	// Create JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "Failed to generate token"}, http.StatusInternalServerError)
		return
	}

	jsonResponse(w, map[string]string{"token": tokenString}, http.StatusOK)
}
