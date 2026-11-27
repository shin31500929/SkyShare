package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"skyshare/internal/database"
	"skyshare/internal/handler"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

func main() {
	// .envを読み込む
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file could not be loaded: %v", err)
	}

	// データベース接続
	pool, err := database.NewPool(context.Background())
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer pool.Close()

	log.Println("PostgreSQL connected successfully")

	// Repository
	userRepository := repository.NewUserRepository(pool)

	// Service
	userService := service.NewUserService(userRepository)

	// Handler
	userHandler := handler.NewUserHandler(userService)

	// Gin
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(503, gin.H{
				"service": "skyshare-api",
				"status":  "unavailable",
			})
			return
		}

		c.JSON(200, gin.H{
			"service": "skyshare-api",
			"status":  "ok",
		})
	})

	// User routes
	router.POST("/users", userHandler.CreateUser)
	router.GET("/users/:id", userHandler.GetUser)

	// Start server
	log.Println("Starting server on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Server startup failed: %v", err)
	}
}
