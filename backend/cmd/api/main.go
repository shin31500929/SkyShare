package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv" //.envファイルを読み込む

	"skyshare/internal/auth"
	"skyshare/internal/database"
	"skyshare/internal/handler"
	"skyshare/internal/middleware"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// .envを読み込む
	if err := godotenv.Load(); err != nil {
		//os側で環境変数がすでに設定されている場合、.envがなくても動作する可能性がある
		log.Printf("Warning: .env file could not be loaded: %v", err)
	}

	// SIGINT / SIGTERMを監視する
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop() //関数が終了するとき、シグナル監視を停止する

	// データベース接続
	pool, err := database.NewPool(context.Background())
	if err != nil {
		return fmt.Errorf("database initialization failed: %w", err)
	}
	defer pool.Close() //関数が終了するとき、コネクションプールを閉じてDB接続を開放する

	log.Println("PostgreSQL connected successfully")

	// Repository
	userRepository := repository.NewUserRepository(pool)

	// Service
	userService := service.NewUserService(userRepository)

	// Handler
	userHandler := handler.NewUserHandler(userService)

	jwtSecret := os.Getenv("JWT_SECRET")
	jwtIssuer := os.Getenv("JWT_ISSUER")
	if jwtIssuer == "" {
		jwtIssuer = "skyshare"
	}

	accessTTL, err := durationFromEnv("JWT_ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return err
	}
	refreshTTL, err := durationFromEnv("REFRESH_TOKEN_TTL", 30*24*time.Hour)
	if err != nil {
		return err
	}

	jwtManager, err := auth.NewJWTManager(jwtSecret, jwtIssuer, accessTTL)
	if err != nil {
		return fmt.Errorf("JWT initialization failed: %w", err)
	}
	refreshTokenRepository := repository.NewRefreshTokenRepository(pool)
	authService, err := service.NewAuthService(refreshTokenRepository, jwtManager, refreshTTL)
	if err != nil {
		return fmt.Errorf("auth service initialization failed: %w", err)
	}
	authHandler := handler.NewAuthHandler(authService)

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

	// Auth routes
	router.POST("/auth/refresh", authHandler.Refresh)
	router.POST("/auth/logout", authHandler.Logout)

	// Protected routes
	router.GET(
		"/auth/me",
		middleware.AuthRequired(jwtManager),
		userHandler.Me,
	)

	//HTTP Server
	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// サーバーを別のgoroutineで起動
	serverErrors := make(chan error, 1)

	go func() {
		log.Println("Starting server on :8080")
		serverErrors <- server.ListenAndServe()
	}()

	//サーバーエラーまたは終了シグナルを待機
	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server failed: %w", err)
		}

	case <-ctx.Done():
		log.Println("Shutdown signal received")

		//最大10秒間、処理中のリクエストの終了を待つ
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil { //10秒以内に終了できなければ、強制終了
			log.Printf("Graceful shutdown failed: %v", err)

			//タイムアウト時は強制的に接続を閉じる
			if closeErr := server.Close(); closeErr != nil {
				log.Printf("Server close failed: %v", closeErr)
			}

			return fmt.Errorf("server shutdown failed: %w", err)
		}

		//サーバーの終了を確認
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server shutdown error: %w", err)
		}

		log.Println("Server stopped gracefully")
	}

	return nil
}

func durationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", name)
	}
	return duration, nil
}
