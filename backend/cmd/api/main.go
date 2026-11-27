package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv" //.envファイルを読み込む

	"skyshare/internal/database"
	"skyshare/internal/handler"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

func main() {
	// .envを読み込む
	if err := godotenv.Load(); err != nil {
		//os側で環境変数がすでに設定されている場合、.envがなくても動作する可能性がある
		log.Printf("Warning: .env file could not be loaded: %v", err)
	}

	// データベース接続
	pool, err := database.NewPool(context.Background())
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer pool.Close() //関数が終了するとき、コネクションプールを閉じてDB接続を開放する

	log.Println("PostgreSQL connected successfully")

	// Repository
	userRepository := repository.NewUserRepository(pool)

	// Service
	userService := service.NewUserService(userRepository)

	// Handler
	userHandler := handler.NewUserHandler(userService)

	// Gin
	router := gin.Default() //Ginの初期化

	// Health check
	router.GET("/health", func(c *gin.Context) {
		//3秒のタイムアウトを設定
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			3*time.Second,
		)
		defer cancel()

		//DB接続状態
		if err := pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"service":  "skyshare-api",
				"status":   "unavailable",
				"database": "disconnected",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"service":  "skyshare-api",
			"status":   "ok",
			"database": "connected",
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
