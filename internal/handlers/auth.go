package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/anupamavm/GoLangOps/internal/service"
)

type AuthHandler struct {
    service *service.AuthService
}

func NewAuthHandler(service *service.AuthService) *AuthHandler {
    return &AuthHandler{service: service}
}

type SignupRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
    var req SignupRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        jsonResponse(w, map[string]string{"error": "Invalid JSON"}, http.StatusBadRequest)
        return
    }

    user, err := h.service.Signup(req.Name, req.Email, req.Password)
    if err != nil {
        status, msg := errorToHTTP(err)
        jsonResponse(w, map[string]string{"error": msg}, status)
        return
    }

    jsonResponse(w, map[string]string{"message": "User created", "email": user.Email}, http.StatusCreated)
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    var req LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        jsonResponse(w, map[string]string{"error": "Invalid JSON"}, http.StatusBadRequest)
        return
    }

    token, err := h.service.Login(req.Email, req.Password)
    if err != nil {
        status, msg := errorToHTTP(err)
        jsonResponse(w, map[string]string{"error": msg}, status)
        return
    }

    jsonResponse(w, map[string]string{"token": token}, http.StatusOK)
}

// Helper functions
func jsonResponse(w http.ResponseWriter, data any, status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func errorToHTTP(err error) (int, string) {
    switch err {
    case service.ErrMissingFields:
        return http.StatusBadRequest, "All fields are required"
    case service.ErrInvalidEmail:
        return http.StatusBadRequest, "Invalid email format"
    case service.ErrWeakPassword:
        return http.StatusBadRequest, "Password must be at least 8 characters"
    case service.ErrEmailAlreadyExists:
        return http.StatusConflict, "Email already registered"
    case service.ErrInvalidCredentials:
        return http.StatusUnauthorized, "Invalid email or password"
    default:
        return http.StatusInternalServerError, "Server error"
    }
}