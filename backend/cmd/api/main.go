package main

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata" // 端末から送られたタイムゾーンを、サーバーにtzdataが無くても読めるようにする

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv" //.envファイルを読み込む

	"skyshare/internal/auth"
	"skyshare/internal/database"
	"skyshare/internal/geo"
	"skyshare/internal/handler"
	"skyshare/internal/middleware"
	"skyshare/internal/notify"
	"skyshare/internal/oauth"
	"skyshare/internal/repository"
	"skyshare/internal/service"
	"skyshare/internal/sky"
	"skyshare/internal/storage"
	"skyshare/internal/weather"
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

	jwtAudience := os.Getenv("JWT_AUDIENCE")
	if jwtAudience == "" {
		jwtAudience = "skyshare-api"
	}

	accessTTL, err := durationFromEnv("JWT_ACCESS_TTL", 15*time.Minute)
	if err != nil {
		return err
	}

	refreshTTL, err := durationFromEnv("REFRESH_TOKEN_TTL", 30*24*time.Hour)
	if err != nil {
		return err
	}

	jwtManager, err := auth.NewJWTManager(
		jwtSecret,
		jwtIssuer,
		jwtAudience,
		accessTTL,
	)
	if err != nil {
		return fmt.Errorf("JWT initialization failed: %w", err)
	}

	refreshTokenRepository := repository.NewRefreshTokenRepository(pool)
	authService, err := service.NewAuthService(refreshTokenRepository, jwtManager, refreshTTL)
	if err != nil {
		return fmt.Errorf("auth service initialization failed: %w", err)
	}
	authHandler := handler.NewAuthHandler(authService)

	// OAuth providers (Google / X)
	oauthProviders, err := oauthProvidersFromEnv()
	if err != nil {
		return fmt.Errorf("OAuth provider initialization failed: %w", err)
	}
	if len(oauthProviders) == 0 {
		log.Println("Warning: no OAuth provider is configured; login is disabled")
	}

	identityRepository := repository.NewIdentityRepository(pool)
	oauthService, err := service.NewOAuthService(oauthProviders, identityRepository, authService)
	if err != nil {
		return fmt.Errorf("OAuth service initialization failed: %w", err)
	}
	oauthHandler := handler.NewOAuthHandler(oauthService)

	// 投稿画像の保存先（R2 / ローカル）
	imageStorage, localStorage, err := storageFromEnv()
	if err != nil {
		return fmt.Errorf("storage initialization failed: %w", err)
	}

	// 時間帯（昼・夜のランダムな時刻）と天気
	schedule := timeSlotScheduleFromEnv(jwtSecret)
	postOptions := []service.PostServiceOption{service.WithTimeSlots(schedule)}
	if weatherClient := weatherClientFromEnv(); weatherClient != nil {
		postOptions = append(postOptions, service.WithWeather(weatherClient))
	} else {
		log.Println("Weather is disabled (WEATHER_PROVIDER=off)")
	}

	// 地図に出す位置をずらすための鍵（変えると、同じ場所のずれ方も変わる）
	postOptions = append(postOptions, service.WithBlurrer(geo.NewBlurrer(deriveKey(jwtSecret, "skyshare map locations"))))

	// プッシュ通知：端末の登録と、時間帯の始まり・おすそわけの通知
	pushDeviceRepository := repository.NewPushDeviceRepository(pool)
	pushDeviceHandler := handler.NewPushDeviceHandler(service.NewPushDeviceService(pushDeviceRepository))
	if pushNotificationsEnabled() {
		sender := notify.NewExpoClient(
			strings.TrimSpace(os.Getenv("EXPO_PUSH_URL")),
			os.Getenv("EXPO_ACCESS_TOKEN"),
			nil,
		)
		go notify.NewNotifier(pushDeviceRepository, sender, schedule).Run(ctx)
		postOptions = append(postOptions, service.WithPostNotifier(notify.NewOsusowake(pushDeviceRepository, sender)))
		log.Println("Push notifications are enabled")
	} else {
		log.Println("Push notifications are disabled (PUSH_NOTIFICATIONS=off)")
	}

	postRepository := repository.NewPostRepository(pool)
	postService := service.NewPostService(postRepository, imageStorage, postOptions...)
	postHandler := handler.NewPostHandler(postService)

	notificationService := service.NewNotificationService(repository.NewNotificationSettingsRepository(pool))
	notificationHandler := handler.NewNotificationHandler(notificationService)

	followRepository := repository.NewFollowRepository(pool)
	followService := service.NewFollowService(followRepository)
	followHandler := handler.NewFollowHandler(followService)

	var localUploadHandler *handler.LocalUploadHandler
	if localStorage != nil {
		localUploadHandler = handler.NewLocalUploadHandler(localStorage)
	}

	// CORS configuration
	allowedOrigins := strings.Split(
		os.Getenv("CORS_ALLOWED_ORIGINS"),
		",",
	)

	corsMiddleware, err := middleware.NewCORSMiddleware(allowedOrigins)
	if err != nil {
		return fmt.Errorf("CORS initialization failed: %w", err)
	}

	// Gin
	router := gin.Default() //Ginの初期化

	router.Use(corsMiddleware)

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

	registerRoutes(router, routeHandlers{
		user:         userHandler,
		auth:         authHandler,
		oauth:        oauthHandler,
		post:         postHandler,
		notification: notificationHandler,
		pushDevice:   pushDeviceHandler,
		follow:       followHandler,
		localUploads: localUploadHandler,
		authRequired: middleware.AuthRequired(jwtManager),
	})

	//HTTP Server
	server := newHTTPServer(":8080", router)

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

type routeHandlers struct {
	user         *handler.UserHandler
	auth         *handler.AuthHandler
	oauth        *handler.OAuthHandler
	post         *handler.PostHandler
	follow       *handler.FollowHandler
	notification *handler.NotificationHandler
	pushDevice   *handler.PushDeviceHandler
	localUploads *handler.LocalUploadHandler // STORAGE_DRIVER=local のときだけ
	authRequired gin.HandlerFunc
}

// APIのルーティングを登録する
// ユーザーの作成はOAuthログイン（初回）で行うため、POST /users は公開しない
func registerRoutes(router *gin.Engine, h routeHandlers) {
	// JSON APIはリクエストボディを1MBまでに制限する
	// （画像本体はAPIを通さず、署名付きURLへ直接アップロードする）
	api := router.Group("/", maxRequestBodySize(1<<20))

	// Public routes
	api.GET("/users/:id", h.user.GetUser)

	// Auth routes
	api.POST("/auth/oauth/:provider", h.oauth.Login)
	api.POST("/auth/refresh", h.auth.Refresh)
	api.POST("/auth/logout", h.auth.Logout)

	// Authenticated routes
	authenticated := api.Group("/", h.authRequired)
	authenticated.GET("/auth/me", h.user.Me)
	authenticated.PATCH("/auth/me", h.user.UpdateMe)

	// Posts
	authenticated.POST("/uploads/presigned-url", h.post.CreateUploadURL)
	authenticated.POST("/posts", h.post.CreatePost)
	authenticated.GET("/posts", h.post.ListPosts)
	authenticated.GET("/posts/:id", h.post.GetPost)
	authenticated.GET("/map/posts", h.post.ListMapPosts)
	authenticated.DELETE("/posts/:id", h.post.DeletePost)
	authenticated.GET("/users/:id/posts", h.post.ListUserPosts)
	authenticated.GET("/users/:id/sky-days", h.post.ListSkyDays)
	authenticated.PUT("/posts/:id/reactions/:kind", h.post.AddReaction)
	authenticated.DELETE("/posts/:id/reactions/:kind", h.post.RemoveReaction)

	// Time slots / notification settings
	authenticated.GET("/time-slots/current", h.post.CurrentTimeSlot)
	authenticated.GET("/settings/notifications", h.notification.GetSettings)
	authenticated.PATCH("/settings/notifications", h.notification.UpdateSettings)
	authenticated.PUT("/devices/push-token", h.pushDevice.Register)
	authenticated.DELETE("/devices/push-token", h.pushDevice.Unregister)

	// Follows
	authenticated.GET("/users/:id/profile", h.follow.GetProfile)
	authenticated.PUT("/users/:id/follow", h.follow.Follow)
	authenticated.DELETE("/users/:id/follow", h.follow.Unfollow)
	authenticated.GET("/users/:id/followers", h.follow.ListFollowers)
	authenticated.GET("/users/:id/following", h.follow.ListFollowing)
	authenticated.GET("/search/users", h.follow.SearchUsers)

	// ローカル保存時の画像アップロード・配信（署名付きURLで認可するのでBearerは不要）
	if h.localUploads != nil {
		router.PUT(storage.LocalPathPrefix+"*key", h.localUploads.Upload)
		router.GET(storage.LocalPathPrefix+"*key", h.localUploads.Serve)
	}
}

// 環境変数から画像の保存先を作る
// STORAGE_DRIVER=local（既定）：APIサーバーのディスクに保存（開発用）
// STORAGE_DRIVER=r2：Cloudflare R2 に保存
func storageFromEnv() (storage.Storage, *storage.LocalStorage, error) {
	driver := strings.ToLower(strings.TrimSpace(os.Getenv("STORAGE_DRIVER")))

	switch driver {
	case "", "local":
		dir := strings.TrimSpace(os.Getenv("LOCAL_STORAGE_DIR"))
		if dir == "" {
			dir = "./data/uploads"
		}
		baseURL := strings.TrimSpace(os.Getenv("API_PUBLIC_URL"))
		if baseURL == "" {
			baseURL = "http://localhost:8080"
		}
		local, err := storage.NewLocalStorage(dir, baseURL)
		if err != nil {
			return nil, nil, err
		}
		log.Printf("Storing post images locally in %s", dir)
		return local, local, nil

	case "r2":
		r2, err := storage.NewR2Storage(storage.R2Config{
			AccountID:       strings.TrimSpace(os.Getenv("R2_ACCOUNT_ID")),
			AccessKeyID:     strings.TrimSpace(os.Getenv("R2_ACCESS_KEY_ID")),
			SecretAccessKey: strings.TrimSpace(os.Getenv("R2_SECRET_ACCESS_KEY")),
			Bucket:          strings.TrimSpace(os.Getenv("R2_BUCKET")),
			PublicBaseURL:   strings.TrimSpace(os.Getenv("R2_PUBLIC_BASE_URL")),
		})
		if err != nil {
			return nil, nil, err
		}
		return r2, nil, nil

	default:
		return nil, nil, fmt.Errorf("unknown STORAGE_DRIVER %q (use local or r2)", driver)
	}
}

// 環境変数から有効なOAuthプロバイダーを生成する（未設定のプロバイダーは無効）
func oauthProvidersFromEnv() ([]oauth.Provider, error) {
	var providers []oauth.Provider

	if ids := listFromEnv("GOOGLE_CLIENT_IDS"); len(ids) > 0 {
		p, err := oauth.NewGoogleProvider(ids, nil)
		if err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}

	if clientID := strings.TrimSpace(os.Getenv("X_CLIENT_ID")); clientID != "" {
		p, err := oauth.NewXProvider(clientID, os.Getenv("X_CLIENT_SECRET"), nil)
		if err != nil {
			return nil, err
		}
		providers = append(providers, p)
	}

	return providers, nil
}

// カンマ区切りの環境変数を空要素を除いたスライスにする
func listFromEnv(name string) []string {
	var values []string
	for _, v := range strings.Split(os.Getenv(name), ",") {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}
	return values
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

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func maxRequestBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}

		body := c.Request.Body

		// リクエストボディのサイズを制限して読み込む
		limitedBody := http.MaxBytesReader(
			c.Writer,
			body,
			maxBytes,
		)

		data, err := io.ReadAll(limitedBody)
		body.Close()

		if err != nil {
			var maxBytesErr *http.MaxBytesError

			if errors.As(err, &maxBytesErr) {
				c.AbortWithStatusJSON(
					http.StatusRequestEntityTooLarge,
					gin.H{
						"error": "request body too large",
					},
				)
				return
			}

			c.AbortWithStatusJSON(
				http.StatusBadRequest,
				gin.H{
					"error": "failed to read request body",
				},
			)
			return
		}

		// 読み込んだボディを後続のハンドラーで再利用できるようにする
		c.Request.Body = io.NopCloser(bytes.NewReader(data))

		c.Next()
	}
}

// 昼・夜のランダムな時刻を決める鍵。TIME_SLOT_SECRET が無ければ JWT_SECRET から作る
// （鍵を変えるとその日の時刻も変わる）
func timeSlotScheduleFromEnv(jwtSecret string) *sky.Schedule {
	if secret := strings.TrimSpace(os.Getenv("TIME_SLOT_SECRET")); secret != "" {
		return sky.NewSchedule([]byte(secret))
	}
	return sky.NewSchedule(deriveKey(jwtSecret, "skyshare time slots"))
}

// deriveKey は JWT_SECRET から用途ごとの鍵を作る
func deriveKey(jwtSecret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(jwtSecret))
	mac.Write([]byte(purpose))
	return mac.Sum(nil)
}

// WEATHER_PROVIDER=open-meteo（既定）/ off
func weatherClientFromEnv() weather.Client {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("WEATHER_PROVIDER"))) {
	case "off", "none", "disabled":
		return nil
	default:
		return weather.NewOpenMeteo(strings.TrimSpace(os.Getenv("WEATHER_API_BASE_URL")), nil)
	}
}

// PUSH_NOTIFICATIONS=on（既定）/ off
func pushNotificationsEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("PUSH_NOTIFICATIONS"))) {
	case "off", "false", "0", "disabled":
		return false
	default:
		return true
	}
}
