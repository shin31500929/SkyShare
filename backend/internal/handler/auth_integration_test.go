package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"skyshare/internal/auth"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

type authIntegrationFixture struct {
	pool        *pgxpool.Pool
	user        *model.User
	jwtManager  *auth.JWTManager
	authService *service.AuthService
	router      *gin.Engine
}

// PostgreSQL・AuthService・AuthHandlerを接続したテスト環境
func setupAuthIntegrationTest(t *testing.T) *authIntegrationFixture {
	t.Helper()

	pool, userService := setupUserIntegrationTest(t)

	ctx := context.Background()

	// テストユーザーを作成
	user := &model.User{
		Username:    "auth_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12],
		DisplayName: "Auth Integration Test",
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

	// JWTManagerを作成
	jwtManager, err := auth.NewJWTManager(
		secret,
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWTManager: %v", err)
	}

	// 実際のPostgreSQL Repositoryを使用
	refreshRepo := repository.NewRefreshTokenRepository(pool)

	// AuthServiceを作成
	authService, err := service.NewAuthService(
		refreshRepo,
		jwtManager,
		time.Hour,
	)
	if err != nil {
		t.Fatalf("failed to create AuthService: %v", err)
	}

	// 実際のAuthHandlerをRouterに接続
	gin.SetMode(gin.TestMode)

	router := gin.New()
	authHandler := NewAuthHandler(authService)

	router.POST("/auth/refresh", authHandler.Refresh)
	router.POST("/auth/logout", authHandler.Logout)

	return &authIntegrationFixture{
		pool:        pool,
		user:        user,
		jwtManager:  jwtManager,
		authService: authService,
		router:      router,
	}
}

// JSON形式のHTTPリクエストを実行
func sendAuthIntegrationRequest(
	t *testing.T,
	router *gin.Engine,
	method string,
	path string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	requestBody, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("failed to marshal request body: %v", err)
	}

	request := httptest.NewRequest(
		method,
		path,
		bytes.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

// Refresh TokenからファミリーIDを取得
func getRefreshTokenFamilyID(
	t *testing.T,
	pool *pgxpool.Pool,
	rawToken string,
) string {
	t.Helper()

	tokenHash, err := auth.HashRefreshToken(rawToken)
	if err != nil {
		t.Fatalf("failed to hash refresh token: %v", err)
	}

	var familyID string

	err = pool.QueryRow(
		context.Background(),
		`
			SELECT family_id::text
			FROM refresh_tokens
			WHERE token_hash = $1
		`,
		tokenHash,
	).Scan(&familyID)

	if err != nil {
		t.Fatalf("failed to find refresh token family: %v", err)
	}

	return familyID
}

// Refresh Tokenが失効していることを確認
func assertTokenFamilyRevoked(
	t *testing.T,
	pool *pgxpool.Pool,
	familyID string,
) {
	t.Helper()

	var totalCount int
	var revokedCount int

	err := pool.QueryRow(
		context.Background(),
		`
			SELECT
				COUNT(*),
				COUNT(*) FILTER (WHERE revoked_at IS NOT NULL)
			FROM refresh_tokens
			WHERE family_id = $1
		`,
		familyID,
	).Scan(&totalCount, &revokedCount)

	if err != nil {
		t.Fatalf("failed to count refresh tokens: %v", err)
	}

	if totalCount == 0 {
		t.Fatal("refresh token family does not exist")
	}

	if totalCount != revokedCount {
		t.Fatalf(
			"not all tokens were revoked: total=%d revoked=%d",
			totalCount,
			revokedCount,
		)
	}
}

// 正常なRefreshとToken Rotationを検証
func TestAuthHandler_Refresh_PostgreSQLIntegration(t *testing.T) {
	fixture := setupAuthIntegrationTest(t)

	ctx := context.Background()

	// 初回Tokenペアを発行し、DBに保存
	initialTokens, err := fixture.authService.IssueTokens(
		ctx,
		fixture.user.ID,
	)
	if err != nil {
		t.Fatalf("failed to issue initial tokens: %v", err)
	}

	oldFamilyID := getRefreshTokenFamilyID(
		t,
		fixture.pool,
		initialTokens.RefreshToken,
	)

	// Refresh APIを呼び出す
	response := sendAuthIntegrationRequest(
		t,
		fixture.router,
		http.MethodPost,
		"/auth/refresh",
		map[string]string{
			"refresh_token": initialTokens.RefreshToken,
		},
	)

	if response.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusOK,
			response.Code,
			response.Body.String(),
		)
	}

	// 新しいTokenペアを取得
	var newTokens service.TokenPair

	if err := json.Unmarshal(response.Body.Bytes(), &newTokens); err != nil {
		t.Fatalf("failed to decode token response: %v", err)
	}

	if newTokens.AccessToken == "" || newTokens.RefreshToken == "" {
		t.Fatal("new token pair contains empty token")
	}

	if newTokens.RefreshToken == initialTokens.RefreshToken {
		t.Fatal("refresh token was not rotated")
	}

	// 新しいAccess Tokenの署名とSubjectを検証
	userID, err := fixture.jwtManager.ValidateAccessToken(
		newTokens.AccessToken,
	)
	if err != nil {
		t.Fatalf("new access token is invalid: %v", err)
	}

	if userID != fixture.user.ID {
		t.Fatalf(
			"access token user ID = %q, want %q",
			userID,
			fixture.user.ID,
		)
	}

	// 古いRefresh Tokenが失効していることを確認
	oldHash, err := auth.HashRefreshToken(initialTokens.RefreshToken)
	if err != nil {
		t.Fatalf("failed to hash old refresh token: %v", err)
	}

	var oldRevoked bool

	err = fixture.pool.QueryRow(
		ctx,
		`
			SELECT revoked_at IS NOT NULL
			FROM refresh_tokens
			WHERE token_hash = $1
		`,
		oldHash,
	).Scan(&oldRevoked)

	if err != nil {
		t.Fatalf("failed to check old token: %v", err)
	}

	if !oldRevoked {
		t.Fatal("old refresh token was not revoked")
	}

	// 新しいRefresh Tokenが同じファミリーに保存されていることを確認
	newHash, err := auth.HashRefreshToken(newTokens.RefreshToken)
	if err != nil {
		t.Fatalf("failed to hash new refresh token: %v", err)
	}

	var newFamilyID string

	err = fixture.pool.QueryRow(
		ctx,
		`
			SELECT family_id::text
			FROM refresh_tokens
			WHERE token_hash = $1
		`,
		newHash,
	).Scan(&newFamilyID)

	if err != nil {
		t.Fatalf("failed to find new refresh token: %v", err)
	}

	if newFamilyID != oldFamilyID {
		t.Fatalf(
			"family ID changed: old=%q new=%q",
			oldFamilyID,
			newFamilyID,
		)
	}
}

// 使用済みRefresh Tokenの再利用を検知する
func TestAuthHandler_Refresh_ReusedToken_PostgreSQLIntegration(t *testing.T) {
	fixture := setupAuthIntegrationTest(t)

	ctx := context.Background()

	initialTokens, err := fixture.authService.IssueTokens(
		ctx,
		fixture.user.ID,
	)
	if err != nil {
		t.Fatalf("failed to issue initial tokens: %v", err)
	}

	familyID := getRefreshTokenFamilyID(
		t,
		fixture.pool,
		initialTokens.RefreshToken,
	)

	// 1回目のRefreshは成功する
	firstResponse := sendAuthIntegrationRequest(
		t,
		fixture.router,
		http.MethodPost,
		"/auth/refresh",
		map[string]string{
			"refresh_token": initialTokens.RefreshToken,
		},
	)

	if firstResponse.Code != http.StatusOK {
		t.Fatalf(
			"first refresh: expected %d, got %d: %s",
			http.StatusOK,
			firstResponse.Code,
			firstResponse.Body.String(),
		)
	}

	// 古いRefresh Tokenを再利用する
	replayResponse := sendAuthIntegrationRequest(
		t,
		fixture.router,
		http.MethodPost,
		"/auth/refresh",
		map[string]string{
			"refresh_token": initialTokens.RefreshToken,
		},
	)

	if replayResponse.Code != http.StatusUnauthorized {
		t.Fatalf(
			"replay: expected %d, got %d: %s",
			http.StatusUnauthorized,
			replayResponse.Code,
			replayResponse.Body.String(),
		)
	}

	// ファミリー全体が失効していることを確認
	assertTokenFamilyRevoked(
		t,
		fixture.pool,
		familyID,
	)
}

// LogoutによるRefresh Tokenファミリーの失効を検証
func TestAuthHandler_Logout_PostgreSQLIntegration(t *testing.T) {
	fixture := setupAuthIntegrationTest(t)

	ctx := context.Background()

	initialTokens, err := fixture.authService.IssueTokens(
		ctx,
		fixture.user.ID,
	)
	if err != nil {
		t.Fatalf("failed to issue initial tokens: %v", err)
	}

	familyID := getRefreshTokenFamilyID(
		t,
		fixture.pool,
		initialTokens.RefreshToken,
	)

	// Logout APIを呼び出す
	response := sendAuthIntegrationRequest(
		t,
		fixture.router,
		http.MethodPost,
		"/auth/logout",
		map[string]string{
			"refresh_token": initialTokens.RefreshToken,
		},
	)

	if response.Code != http.StatusNoContent {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNoContent,
			response.Code,
			response.Body.String(),
		)
	}

	// ファミリー全体が失効していることを確認
	assertTokenFamilyRevoked(
		t,
		fixture.pool,
		familyID,
	)

	// Logout後のRefreshが拒否されることを確認
	refreshResponse := sendAuthIntegrationRequest(
		t,
		fixture.router,
		http.MethodPost,
		"/auth/refresh",
		map[string]string{
			"refresh_token": initialTokens.RefreshToken,
		},
	)

	if refreshResponse.Code != http.StatusUnauthorized {
		t.Fatalf(
			"refresh after logout: expected %d, got %d",
			http.StatusUnauthorized,
			refreshResponse.Code,
		)
	}
}
