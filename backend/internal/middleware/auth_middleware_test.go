package middleware

import (
	"net/http"
	"net/http/httptest" //実際にサーバーを起動せずにHTTP通信をテストするための標準パッケージ
	"testing"           //テストを実行するための標準パッケージ
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"skyshare/internal/auth"
)

func TestAuthRequired(t *testing.T) {
	gin.SetMode(gin.TestMode)

	secret := "01234567890123456789012345678901"

	jwtManager, err := auth.NewJWTManager(
		secret,
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	// テスト用のルーターを作成
	router := gin.New()

	router.GET(
		"/protected",
		AuthRequired(jwtManager),
		func(c *gin.Context) {
			userID, exists := c.Get(UserIDContextKey)
			if !exists {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "user ID not found",
				})
				return
			}

			c.JSON(http.StatusOK, gin.H{
				"user_id": userID,
			})
		},
	)

	// 正常なJWTを生成
	validToken, err := jwtManager.GenerateAccessToken(
		"550e8400-e29b-41d4-a716-446655440000",
	)
	if err != nil {
		t.Fatal(err)
	}

	// 別の秘密鍵を持つJWTマネージャー
	wrongManager, err := auth.NewJWTManager(
		"abcdefghijklmnopqrstuvwxyz123456",
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	wrongToken, err := wrongManager.GenerateAccessToken(
		"550e8400-e29b-41d4-a716-446655440000",
	)
	if err != nil {
		t.Fatal(err)
	}

	// 期限切れのJWTを生成
	expiredToken, err := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"iss": "skyshare-test",
			"sub": "550e8400-e29b-41d4-a716-446655440000",
			"aud": []string{"skyshare-api"},
			"iat": time.Now().Add(-2 * time.Hour).Unix(),
			"exp": time.Now().Add(-1 * time.Hour).Unix(),
		},
	).SignedString([]byte(secret))

	if err != nil {
		t.Fatal(err)
	}

	// 異なるIssuerを持つJWTマネージャー
	wrongIssuerManager, err := auth.NewJWTManager(
		secret,
		"wrong-issuer",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatal(err)
	}

	wrongIssuerToken, err := wrongIssuerManager.GenerateAccessToken(
		"550e8400-e29b-41d4-a716-446655440000",
	)
	if err != nil {
		t.Fatal(err)
	}

	// UUID形式ではないSubjectを持つJWTを生成
	invalidSubjectToken, err := jwtManager.GenerateAccessToken(
		"test-user-id",
	)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name           string
		token          string
		wantStatusCode int
	}{
		{
			name:           "valid JWT",
			token:          "Bearer " + validToken,
			wantStatusCode: http.StatusOK,
		},
		{
			name:           "missing token",
			token:          "",
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "invalid Bearer format",
			token:          "Basic " + validToken,
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "invalid JWT",
			token:          "Bearer invalid-token",
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "wrong secret",
			token:          "Bearer " + wrongToken,
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "expired JWT",
			token:          "Bearer " + expiredToken,
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "wrong issuer",
			token:          "Bearer " + wrongIssuerToken,
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "invalid UUID subject",
			token:          "Bearer " + invalidSubjectToken,
			wantStatusCode: http.StatusUnauthorized,
		},
	}

	//テストケースの実行
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet, //GETリクエスト
				"/protected",   //リクエスト先
				nil,            //リクエストボディなし
			)

			if tt.token != "" {
				req.Header.Set("Authorization", tt.token)
			}

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatusCode {
				t.Errorf(
					"expected status %d, got %d",
					tt.wantStatusCode,
					recorder.Code,
				)
			}
		})
	}
}
