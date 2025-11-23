package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/siddlal/Todo/backend/internal/config"
	"github.com/siddlal/Todo/backend/internal/database"
	"github.com/siddlal/Todo/backend/internal/middleware"
	"github.com/siddlal/Todo/backend/internal/repository"
	"github.com/siddlal/Todo/backend/internal/service"
)

func main() {
	//load config
	cfg := config.Load()

	//connect to databse
	db, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to the database", err)
	}

	defer db.Close()

	//Initialise reposirtory
	userRepo := repository.NewUserRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	//Initialize services

	authService := service.NewAuthService(cfg, userRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, cfg)
	todoHandler := handlers.NewTodoHandler(todoRepo)

	// Gin Setup
	r := gin.Default()

	//CORS - WHAT IS THIS ??

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-type"},
		ALlowCredentials: true,
	}))

	// Auth routes(public)
	auth := r.Group("/api/auth")
	{
		auth.GET("/google", authHandler.GoogleLogin)
		auth.GET("/google/callback", authHandler.GoogleCallback)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)
	}

	/// Protexted Routes

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(authService, userRepo))
	{
		api.GET("/auth/me", authHandler.GetCurrentUser)
		api.Get("/todos", todoHandler.GetTodos)
		api.POST("/todos", todoHandler.CreateTodo)
		api.PUT("/todos/:id", todoHandler.UpdateTodo)
		api.DELETE("/todos/:id", todoHandler.DeleteTodo)

	}

	log.Println("Server running on port:", cfg.Port)
	r.Run(":" + cfg.Port)

}
