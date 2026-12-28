package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/auth"
	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

// テスト用PostgreSQLとUserServiceを準備する
func setupUserIntegrationTest(
	t *testing.T,
) (*pgxpool.Pool, *service.UserService) {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatalf("failed to parse TEST_DATABASE_URL: %v", err)
	}

	// テスト用DB以外への接続を防止
	if config.ConnConfig.Database != "skyshare_test" {
		t.Fatalf(
			"refusing to run integration test against database %q",
			config.ConnConfig.Database,
		)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("failed to ping test database: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	userRepository := repository.NewUserRepository(pool)
	userService := service.NewUserService(userRepository)

	return pool, userService
}

// PostgreSQL・JWT・認証Middleware・Handlerを通した統合テスト
func TestUserHandler_Me_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pool, userService := setupUserIntegrationTest(t)

	ctx := context.Background()

	// 1. テストユーザーを作成
	username := "it_" +
		strings.ReplaceAll(uuid.NewString(), "-", "")[:12]

	user := &model.User{
		Username:    username,
		DisplayName: "Integration Test User",
		Bio:         "Integration test bio",
		AvatarKey:   "avatars/integration-test.png",
	}

	if err := userService.CreateUser(ctx, user); err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	// テスト終了時にユーザーを削除
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_, err := pool.Exec(
			cleanupCtx,
			"DELETE FROM users WHERE id = $1",
			user.ID,
		)
		if err != nil {
			t.Errorf("failed to clean up test user: %v", err)
		}
	})

	secret := "01234567890123456789012345678901"

	// 2. JWTManagerを作成
	jwtManager, err := auth.NewJWTManager(
		secret,
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWTManager: %v", err)
	}

	// 3. 実際のテストユーザーIDでJWTを発行
	token, err := jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	// 4. 実際のMiddlewareとHandlerを接続
	router := gin.New()
	userHandler := NewUserHandler(userService)

	router.GET(
		"/auth/me",
		middleware.AuthRequired(jwtManager),
		userHandler.Me,
	)

	// 5. GET /auth/me を実行
	request := httptest.NewRequest(
		http.MethodGet,
		"/auth/me",
		nil,
	)
	request.Header.Set("Authorization", "Bearer "+token)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	// 6. HTTPステータスを検証
	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusOK,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	// 7. レスポンスJSONをデコード
	var response dto.UserResponse

	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// 8. DBから取得したユーザー情報を検証
	if response.ID != user.ID {
		t.Errorf("ID: expected %q, got %q", user.ID, response.ID)
	}

	if response.Username != user.Username {
		t.Errorf(
			"Username: expected %q, got %q",
			user.Username,
			response.Username,
		)
	}

	if response.DisplayName != user.DisplayName {
		t.Errorf(
			"DisplayName: expected %q, got %q",
			user.DisplayName,
			response.DisplayName,
		)
	}

	if response.Bio != user.Bio {
		t.Errorf("Bio: expected %q, got %q", user.Bio, response.Bio)
	}

	if response.AvatarKey != user.AvatarKey {
		t.Errorf(
			"AvatarKey: expected %q, got %q",
			user.AvatarKey,
			response.AvatarKey,
		)
	}

	if response.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if response.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
}

// /auth/me の異常系統合テスト
func TestUserHandler_Me_AuthenticationFailures(t *testing.T) {
	gin.SetMode(gin.TestMode)

	_, userService := setupUserIntegrationTest(t)

	secret := "01234567890123456789012345678901"

	// テスト用JWTManager
	jwtManager, err := auth.NewJWTManager(
		secret,
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWTManager: %v", err)
	}

	// DBに存在しないUUIDで有効なJWTを発行
	nonexistentUserID := uuid.NewString()

	validToken, err := jwtManager.GenerateAccessToken(nonexistentUserID)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	// 実際のMiddlewareとHandlerを接続
	router := gin.New()
	userHandler := NewUserHandler(userService)

	router.GET(
		"/auth/me",
		middleware.AuthRequired(jwtManager),
		userHandler.Me,
	)

	tests := []struct {
		name           string
		authorization  string
		expectedStatus int
	}{
		{
			name:           "Authorization header is missing",
			authorization:  "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "JWT is invalid",
			authorization:  "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "User does not exist",
			authorization:  "Bearer " + validToken,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(
				http.MethodGet,
				"/auth/me",
				nil,
			)

			if tt.authorization != "" {
				request.Header.Set(
					"Authorization",
					tt.authorization,
				)
			}

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}
		})
	}
}

// PATCH /auth/me をPostgreSQLまで通して確認する（変更・ユーザー名の重複）
func TestUserHandler_UpdateMe_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	newUser := func(prefix string) *model.User {
		u := &model.User{
			Username:    prefix + strings.ReplaceAll(uuid.NewString(), "-", "")[:12],
			DisplayName: "仮の名前",
		}
		if err := userService.CreateUser(ctx, u); err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}
		t.Cleanup(func() {
			_, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", u.ID)
		})
		return u
	}
	me := newUser("me_")
	other := newUser("ot_")

	jwtManager, err := auth.NewJWTManager("01234567890123456789012345678901", "skyshare-test", "skyshare-api", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, err := jwtManager.GenerateAccessToken(me.ID)
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	router.PATCH("/auth/me", middleware.AuthRequired(jwtManager), NewUserHandler(userService).UpdateMe)

	patch := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/auth/me", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	newName := "Sky_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	rec := patch(`{"username":"` + newName + `","display_name":" 空好き ","bio":"夕焼けが好き"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var res dto.UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Username != newName || res.DisplayName != "空好き" || res.Bio != "夕焼けが好き" {
		t.Fatalf("unexpected response: %+v", res)
	}
	if !res.UpdatedAt.After(me.UpdatedAt) && !res.UpdatedAt.Equal(me.UpdatedAt) {
		t.Errorf("updated_at should not go back: %v -> %v", me.UpdatedAt, res.UpdatedAt)
	}

	// 送っていない項目は変わらない
	rec = patch(`{"bio":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Username != newName || res.DisplayName != "空好き" || res.Bio != "" {
		t.Fatalf("unexpected response after partial update: %+v", res)
	}

	// 他人のユーザー名（大文字小文字違いも含む）は使えない
	rec = patch(`{"username":"` + strings.ToUpper(other.Username) + `"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d: %s", rec.Code, rec.Body.String())
	}

	// 自分のユーザー名の大文字小文字だけを変えるのはOK
	rec = patch(`{"username":"` + strings.ToLower(newName) + `"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// 不正な形式
	rec = patch(`{"username":"a b"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
}

// 通知の設定：既定はON、オフにすると保存される
func TestNotificationSettings_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	u := &model.User{Username: "ns_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12], DisplayName: "通知"}
	if err := userService.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", u.ID) })

	jwtManager, err := auth.NewJWTManager("01234567890123456789012345678901", "skyshare-test", "skyshare-api", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	token, _ := jwtManager.GenerateAccessToken(u.ID)

	h := NewNotificationHandler(service.NewNotificationService(repository.NewNotificationSettingsRepository(pool)))
	router := gin.New()
	router.GET("/settings/notifications", middleware.AuthRequired(jwtManager), h.GetSettings)
	router.PATCH("/settings/notifications", middleware.AuthRequired(jwtManager), h.UpdateSettings)

	call := func(method, body string) (int, dto.NotificationSettingsResponse) {
		req := httptest.NewRequest(method, "/settings/notifications", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var res dto.NotificationSettingsResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		return rec.Code, res
	}

	if code, res := call(http.MethodGet, ""); code != http.StatusOK || !res.TimeSlots || !res.Osusowake {
		t.Fatalf("default should be on: %d %+v", code, res)
	}
	if code, res := call(http.MethodPatch, `{"time_slots":false}`); code != http.StatusOK || res.TimeSlots {
		t.Fatalf("update: %d %+v", code, res)
	}
	if code, res := call(http.MethodGet, ""); code != http.StatusOK || res.TimeSlots {
		t.Fatalf("should stay off: %d %+v", code, res)
	}
	if code, res := call(http.MethodPatch, `{"osusowake":false}`); code != http.StatusOK || res.Osusowake || res.TimeSlots {
		t.Fatalf("turning osusowake off should not change time slots: %d %+v", code, res)
	}
	if code, _ := call(http.MethodPatch, `{}`); code != http.StatusBadRequest {
		t.Fatalf("empty update should be 400, got %d", code)
	}
	if code, res := call(http.MethodPatch, `{"time_slots":true}`); code != http.StatusOK || !res.TimeSlots {
		t.Fatalf("turn back on: %d %+v", code, res)
	}
}

// プッシュ通知の端末登録：登録・付け替え・位置の丸め・通知オフ・送信記録・解除
func TestPushDevices_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	newUser := func(prefix string) *model.User {
		u := &model.User{Username: prefix + strings.ReplaceAll(uuid.NewString(), "-", "")[:12], DisplayName: "端末"}
		if err := userService.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", u.ID) })
		return u
	}
	alice, bob := newUser("pa_"), newUser("pb_")

	jwtManager, err := auth.NewJWTManager("01234567890123456789012345678901", "skyshare-test", "skyshare-api", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPushDeviceRepository(pool)
	h := NewPushDeviceHandler(service.NewPushDeviceService(repo))
	router := gin.New()
	router.PUT("/devices/push-token", middleware.AuthRequired(jwtManager), h.Register)
	router.DELETE("/devices/push-token", middleware.AuthRequired(jwtManager), h.Unregister)

	call := func(method string, u *model.User, body string) int {
		token, _ := jwtManager.GenerateAccessToken(u.ID)
		req := httptest.NewRequest(method, "/devices/push-token", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	pushToken := "ExponentPushToken[" + strings.ReplaceAll(uuid.NewString(), "-", "") + "]"
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DELETE FROM push_devices WHERE token = $1", pushToken) })

	if code := call(http.MethodPut, alice, `{"token":"`+pushToken+`","platform":"ios","time_zone":"Asia/Tokyo","latitude":35.68123,"longitude":139.76712}`); code != http.StatusNoContent {
		t.Fatalf("register: %d", code)
	}
	if code := call(http.MethodPut, alice, `{"token":"not-a-token","platform":"ios","time_zone":"Asia/Tokyo"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid token should be 400, got %d", code)
	}
	if code := call(http.MethodPut, alice, `{"token":"`+pushToken+`","platform":"web","time_zone":"Asia/Tokyo"}`); code != http.StatusBadRequest {
		t.Fatalf("web platform should be 400, got %d", code)
	}

	findMine := func() *model.PushDevice {
		devices, err := repo.ListNotifiable(ctx)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range devices {
			if d.Token == pushToken {
				return d
			}
		}
		return nil
	}
	d := findMine()
	if d == nil || d.UserID != alice.ID || d.Latitude == nil || *d.Latitude != 35.68 || *d.Longitude != 139.77 {
		t.Fatalf("location should be rounded to 2 decimals: %+v", d)
	}

	// 同じ端末で Bob がログインし直したら付け替わる
	if code := call(http.MethodPut, bob, `{"token":"`+pushToken+`","platform":"android","time_zone":"Asia/Tokyo"}`); code != http.StatusNoContent {
		t.Fatalf("re-register: %d", code)
	}
	if d = findMine(); d == nil || d.UserID != bob.ID || d.Latitude != nil || d.Platform != "android" {
		t.Fatalf("device should move to bob: %+v", d)
	}

	// 通知をオフにすると対象外
	if err := repository.NewNotificationSettingsRepository(pool).Save(ctx, bob.ID, model.NotificationSettings{TimeSlots: false}); err != nil {
		t.Fatal(err)
	}
	if findMine() != nil {
		t.Fatal("device of a user who turned notifications off must not be listed")
	}

	// 送信記録は1回だけ
	first, err := repo.MarkDelivered(ctx, bob.ID, "day", "2026-12-15")
	if err != nil || !first {
		t.Fatalf("first mark: %v %v", first, err)
	}
	if again, _ := repo.MarkDelivered(ctx, bob.ID, "day", "2026-12-15"); again {
		t.Fatal("second mark should be false")
	}

	// Alice はもう持ち主でないので消せない、Bob は消せる
	if code := call(http.MethodDelete, alice, `{"token":"`+pushToken+`"}`); code != http.StatusNoContent {
		t.Fatalf("unregister by alice: %d", code)
	}
	var count int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM push_devices WHERE token = $1`, pushToken).Scan(&count)
	if count != 1 {
		t.Fatal("alice must not remove bob's device")
	}
	if code := call(http.MethodDelete, bob, `{"token":"`+pushToken+`"}`); code != http.StatusNoContent {
		t.Fatalf("unregister by bob: %d", code)
	}
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM push_devices WHERE token = $1`, pushToken).Scan(&count)
	if count != 0 {
		t.Fatal("device should be removed")
	}
}
