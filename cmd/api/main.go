package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/anupamavm/GoLangOps/internal/db"
	"github.com/anupamavm/GoLangOps/internal/handlers"
	"github.com/anupamavm/GoLangOps/internal/middleware"
)

func main() {
	_ = godotenv.Load()
	db.Init()

	r := chi.NewRouter()
	r.Get("/health", handlers.Health)

	r.Post("/signup", handlers.Signup)
	r.Post("/login", handlers.Login)

	r.Group(func(r chi.Router) {
    r.Use(middleware.AuthMiddleware)
    r.Get("/profile", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("This is a protected endpoint"))
    })
})

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
