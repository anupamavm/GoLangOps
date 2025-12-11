// cmd/api/main.go
package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
    // Load environment variables
    _ = godotenv.Load()

    // Initialize app with all dependencies
    app := NewApp()

    // Setup routes
    router := app.SetupRoutes()

    // Start server
    log.Println("Server running on :8080")
    http.ListenAndServe(":8080", router)
}