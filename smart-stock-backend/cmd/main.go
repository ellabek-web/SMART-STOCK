package main

import (
	"log"
	"net/http"

	"github.com/eliasbek/smart-stock-backend/internal/database"
	"github.com/eliasbek/smart-stock-backend/internal/handlers"
	"github.com/eliasbek/smart-stock-backend/internal/repositories"
	"github.com/eliasbek/smart-stock-backend/internal/services"

	_ "github.com/eliasbek/smart-stock-backend/internal/docs" // Swagger generated docs (important!)

	httpSwagger "github.com/swaggo/http-swagger" // Swagger handler
	"github.com/gorilla/mux"
)

// @title           Smart Stock API
// @version         1.0
// @description     Backend API for Smart Stock - Inventory & Sales Management App
// @termsOfService  http://example.com/terms/

// @contact.name   Your Name
// @contact.email   your.email@example.com

// @license.name   MIT
// @license.url    https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api

func main() {
	database.ConnectDB()

	userRepo := repositories.NewUserRepository(database.DB)
	authService := services.NewAuthService(userRepo)
	authHandler := handlers.NewAuthHandler(authService)

	r := mux.NewRouter()

	// API routes under /api
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/register", authHandler.Register).Methods("POST")
	api.HandleFunc("/login", authHandler.Login).Methods("POST")
	api.HandleFunc("/forgot-password", authHandler.ForgotPassword).Methods("POST")
	api.HandleFunc("/reset-password", authHandler.ResetPassword).Methods("POST")

	// Swagger UI
	r.PathPrefix("/swagger").Handler(httpSwagger.WrapHandler)

	log.Println("Server starting on http://localhost:8080")
	log.Println("Swagger UI available at http://localhost:8080/swagger/index.html")
	http.ListenAndServe(":8080", r)
}