// cmd/api/routes.go
package main

import (
	"net/http"

	"github.com/anupamavm/GoLangOps/internal/handlers"
	"github.com/anupamavm/GoLangOps/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func (app *App) SetupRoutes() *chi.Mux {
    r := chi.NewRouter()

    // Public routes
    r.Get("/health", handlers.Health)
    r.Post("/signup", app.AuthHandler.Signup)
    r.Post("/login", app.AuthHandler.Login)

    // Protected routes
    r.Group(func(r chi.Router) {
        r.Use(middleware.AuthMiddleware)
        r.Get("/profile", func(w http.ResponseWriter, r *http.Request) {
            w.Write([]byte("This is a protected endpoint"))
        })
    })

    return r
}