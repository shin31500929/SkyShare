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

	"skyshare/internal/auth"
	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

// テスト用のUserService
type fakeUserService struct {
	createCalled bool
	getCalled    bool

	createdUser *model.User
	requestedID string

	createErr error
	getErr    error
	getUser   *model.User
}

// CreateUserのモック
func (f *fakeUserService) CreateUser(
	ctx context.Context,
	user *model.User,
) error {
	f.createCalled = true
	f.createdUser = user
	return f.createErr
}

// GetUserのモック
func (f *fakeUserService) GetUser(
	ctx context.Context,
	id string,
) (*model.User, error) {
	f.getCalled = true
	f.requestedID = id
	return f.getUser, f.getErr
}

// UpdateProfileのモック（このファイルのテストでは使わない）
func (f *fakeUserService) UpdateProfile(
	ctx context.Context,
	id string,
	input service.UpdateProfileInput,
) (*model.User, error) {
	return nil, service.ErrInvalidInput
}

// テスト用のRouterを生成
func setupTestRouter(userService UserService) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	handler := NewUserHandler(userService)

	router.POST("/users", handler.CreateUser)
	router.GET("/users/:id", handler.GetUser)

	return router
}

// JWT MiddlewareとUserHandlerを接続したテスト用Router
func setupAuthMeIntegrationRouter(
	t *testing.T,
	userService UserService,
) (*gin.Engine, string) {
	secret := "01234567890123456789012345678901"

	t.Helper()

	gin.SetMode(gin.TestMode)

	// テスト用JWTManagerを生成
	jwtManager, err := auth.NewJWTManager(
		secret,
		"skyshare-test",
		"skyshare-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWTManager: %v", err)
	}

	// テスト用Access Tokenを生成
	token, err := jwtManager.GenerateAccessToken(
		"550e8400-e29b-41d4-a716-446655440000",
	)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	router := gin.New()

	userHandler := NewUserHandler(userService)

	// 実際の認証Middlewareを適用
	router.GET(
		"/auth/me",
		middleware.AuthRequired(jwtManager),
		userHandler.Me,
	)

	return router, token
}

// GET /auth/me のテスト用Router
func setupMeTestRouter(
	userService UserService,
	contextValue any,
	setContext bool,
) *gin.Engine { //Gin Routerを返す
	gin.SetMode(gin.TestMode)

	router := gin.New()
	userHandler := NewUserHandler(userService)

	router.GET("/auth/me", func(c *gin.Context) {
		if setContext {
			c.Set(middleware.UserIDContextKey, contextValue)
		}
		c.Next()
	}, userHandler.Me)

	return router
}

// POST /users のテスト
func TestCreateUserHandler(t *testing.T) {
	tests := []struct {
		name              string
		requestBody       string
		serviceErr        error
		wantStatus        int
		wantError         string
		wantServiceCalled bool
	}{
		{
			name: "正常なユーザー登録",
			requestBody: `{
				"username": "test_user",
				"display_name": "Test User",
				"bio": "Hello",
				"avatar_key": "avatar/test.png"
			}`,
			wantStatus:        http.StatusCreated,
			wantServiceCalled: true,
		},
		{
			name:              "不正なJSON",
			requestBody:       `{"username":`,
			wantStatus:        http.StatusBadRequest,
			wantError:         "invalid request body",
			wantServiceCalled: false,
		},
		{
			name: "入力値が不正",
			requestBody: `{
				"username": "ab",
				"display_name": "Test User"
			}`,
			serviceErr:        service.ErrInvalidInput,
			wantStatus:        http.StatusBadRequest,
			wantError:         service.ErrInvalidInput.Error(),
			wantServiceCalled: true,
		},
		{
			name: "Usernameが重複",
			requestBody: `{
				"username": "test_user",
				"display_name": "Test User"
			}`,
			serviceErr:        service.ErrUsernameAlreadyExists,
			wantStatus:        http.StatusConflict,
			wantError:         "username already exists",
			wantServiceCalled: true,
		},
		{
			name: "内部エラー",
			requestBody: `{
				"username": "test_user",
				"display_name": "Test User"
			}`,
			serviceErr:        context.DeadlineExceeded,
			wantStatus:        http.StatusInternalServerError,
			wantError:         "internal server error",
			wantServiceCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &fakeUserService{
				createErr: tt.serviceErr,
			}

			router := setupTestRouter(mockService)

			req := httptest.NewRequest(
				http.MethodPost,
				"/users",
				strings.NewReader(tt.requestBody),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			// HTTPステータスコードの確認
			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d",
					recorder.Code,
					tt.wantStatus,
				)
			}

			// Serviceが呼び出されたか確認
			if mockService.createCalled != tt.wantServiceCalled {
				t.Errorf(
					"CreateUser called = %v, want %v",
					mockService.createCalled,
					tt.wantServiceCalled,
				)
			}

			// エラーレスポンスの確認
			if tt.wantError != "" {
				var response map[string]string

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response["error"] != tt.wantError {
					t.Errorf(
						"error = %q, want %q",
						response["error"],
						tt.wantError,
					)
				}

				return
			}

			// 正常レスポンスの確認
			var response dto.UserResponse

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.Username != "test_user" {
				t.Errorf(
					"Username = %q, want %q",
					response.Username,
					"test_user",
				)
			}

			if response.DisplayName != "Test User" {
				t.Errorf(
					"DisplayName = %q, want %q",
					response.DisplayName,
					"Test User",
				)
			}

			if mockService.createdUser == nil {
				t.Fatal("Service did not receive a user")
			}

			if mockService.createdUser.AvatarKey != "avatar/test.png" {
				t.Errorf(
					"AvatarKey = %q, want %q",
					mockService.createdUser.AvatarKey,
					"avatar/test.png",
				)
			}
		})
	}
}

// GET /users/:id のテスト
func TestGetUserHandler(t *testing.T) {
	const validID = "550e8400-e29b-41d4-a716-446655440000"

	expectedUser := &model.User{
		ID:          validID,
		Username:    "test_user",
		DisplayName: "Test User",
		Bio:         "Hello",
		AvatarKey:   "avatar/test.png",
		CreatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name              string
		id                string
		serviceErr        error
		serviceUser       *model.User
		wantStatus        int
		wantError         string
		wantServiceCalled bool
	}{
		{
			name:              "正常なユーザー取得",
			id:                validID,
			serviceUser:       expectedUser,
			wantStatus:        http.StatusOK,
			wantServiceCalled: true,
		},
		{
			name:              "不正なUUID",
			id:                "invalid-uuid",
			wantStatus:        http.StatusBadRequest,
			wantError:         "invalid user ID",
			wantServiceCalled: false,
		},
		{
			name:              "ユーザーが存在しない",
			id:                validID,
			serviceErr:        service.ErrUserNotFound,
			wantStatus:        http.StatusNotFound,
			wantError:         "user not found",
			wantServiceCalled: true,
		},
		{
			name:              "入力値が不正",
			id:                validID,
			serviceErr:        service.ErrInvalidInput,
			wantStatus:        http.StatusBadRequest,
			wantError:         service.ErrInvalidInput.Error(),
			wantServiceCalled: true,
		},
		{
			name:              "内部エラー",
			id:                validID,
			serviceErr:        context.DeadlineExceeded,
			wantStatus:        http.StatusInternalServerError,
			wantError:         "internal server error",
			wantServiceCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &fakeUserService{
				getUser: tt.serviceUser,
				getErr:  tt.serviceErr,
			}

			router := setupTestRouter(mockService)

			req := httptest.NewRequest(
				http.MethodGet,
				"/users/"+tt.id,
				bytes.NewReader(nil),
			)

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			// HTTPステータスコードの確認
			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d",
					recorder.Code,
					tt.wantStatus,
				)
			}

			// Serviceが呼び出されたか確認
			if mockService.getCalled != tt.wantServiceCalled {
				t.Errorf(
					"GetUser called = %v, want %v",
					mockService.getCalled,
					tt.wantServiceCalled,
				)
			}

			// エラーレスポンスの確認
			if tt.wantError != "" {
				var response map[string]string

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response["error"] != tt.wantError {
					t.Errorf(
						"error = %q, want %q",
						response["error"],
						tt.wantError,
					)
				}

				return
			}

			// 正常レスポンスの確認
			var response dto.UserResponse

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.ID != validID {
				t.Errorf(
					"ID = %q, want %q",
					response.ID,
					validID,
				)
			}

			if response.Username != "test_user" {
				t.Errorf(
					"Username = %q, want %q",
					response.Username,
					"test_user",
				)
			}

			if response.DisplayName != "Test User" {
				t.Errorf(
					"DisplayName = %q, want %q",
					response.DisplayName,
					"Test User",
				)
			}

			if mockService.requestedID != validID {
				t.Errorf(
					"requested ID = %q, want %q",
					mockService.requestedID,
					validID,
				)
			}
		})
	}
}

// GET /auth/me のテスト
func TestMeHandler(t *testing.T) {
	const validID = "550e8400-e29b-41d4-a716-446655440000"

	expectedUser := &model.User{
		ID:          validID,
		Username:    "test_user",
		DisplayName: "Test User",
		Bio:         "Hello",
		AvatarKey:   "avatar/test.png",
		CreatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name              string
		contextValue      any
		setContext        bool
		serviceUser       *model.User
		serviceErr        error
		wantStatus        int
		wantError         string
		wantServiceCalled bool
	}{
		{
			name:              "正常なユーザー取得",
			contextValue:      validID,
			setContext:        true,
			serviceUser:       expectedUser,
			wantStatus:        http.StatusOK,
			wantServiceCalled: true,
		},
		{
			name:              "UserIDがContextに存在しない",
			wantStatus:        http.StatusUnauthorized,
			wantError:         "unauthorized",
			wantServiceCalled: false,
		},
		{
			name:              "UserIDが文字列以外",
			contextValue:      123,
			setContext:        true,
			wantStatus:        http.StatusUnauthorized,
			wantError:         "unauthorized",
			wantServiceCalled: false,
		},
		{
			name:              "ユーザーが存在しない",
			contextValue:      validID,
			setContext:        true,
			serviceErr:        service.ErrUserNotFound,
			wantStatus:        http.StatusNotFound,
			wantError:         "user not found",
			wantServiceCalled: true,
		},
		{
			name:              "内部エラー",
			contextValue:      validID,
			setContext:        true,
			serviceErr:        context.DeadlineExceeded,
			wantStatus:        http.StatusInternalServerError,
			wantError:         "internal server error",
			wantServiceCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &fakeUserService{
				getUser: tt.serviceUser,
				getErr:  tt.serviceErr,
			}

			router := setupMeTestRouter(
				mockService,
				tt.contextValue,
				tt.setContext,
			)

			req := httptest.NewRequest(
				http.MethodGet,
				"/auth/me",
				nil,
			)

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			// HTTPステータスコードの確認
			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d",
					recorder.Code,
					tt.wantStatus,
				)
			}

			// Serviceが呼び出されたか確認
			if mockService.getCalled != tt.wantServiceCalled {
				t.Errorf(
					"GetUser called = %v, want %v",
					mockService.getCalled,
					tt.wantServiceCalled,
				)
			}

			// エラーレスポンスの確認
			if tt.wantError != "" {
				var response map[string]string

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response["error"] != tt.wantError {
					t.Errorf(
						"error = %q, want %q",
						response["error"],
						tt.wantError,
					)
				}

				return
			}

			// 正常レスポンスの確認
			var response dto.UserResponse

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if response.ID != validID {
				t.Errorf(
					"ID = %q, want %q",
					response.ID,
					validID,
				)
			}

			if response.Username != "test_user" {
				t.Errorf(
					"Username = %q, want %q",
					response.Username,
					"test_user",
				)
			}

			if mockService.requestedID != validID {
				t.Errorf(
					"requested ID = %q, want %q",
					mockService.requestedID,
					validID,
				)
			}
		})
	}
}

// JWT MiddlewareとGET /auth/meの統合テスト
func TestAuthMeIntegration(t *testing.T) {
	const validID = "550e8400-e29b-41d4-a716-446655440000"

	expectedUser := &model.User{
		ID:          validID,
		Username:    "test_user",
		DisplayName: "Test User",
		Bio:         "Hello",
		AvatarKey:   "avatar/test.png",
		CreatedAt:   time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:   time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}

	mockService := &fakeUserService{
		getUser: expectedUser,
	}

	router, validToken := setupAuthMeIntegrationRouter(
		t,
		mockService,
	)

	tests := []struct {
		name              string
		authorization     string
		wantStatus        int
		wantError         string
		wantServiceCalled bool
	}{
		{
			name:              "正常なJWT",
			authorization:     "Bearer " + validToken,
			wantStatus:        http.StatusOK,
			wantServiceCalled: true,
		},
		{
			name:              "Authorizationヘッダーなし",
			authorization:     "",
			wantStatus:        http.StatusUnauthorized,
			wantError:         "unauthorized",
			wantServiceCalled: false,
		},
		{
			name:              "不正なJWT",
			authorization:     "Bearer invalid-token",
			wantStatus:        http.StatusUnauthorized,
			wantError:         "unauthorized",
			wantServiceCalled: false,
		},
		{
			name:              "Bearer形式ではない",
			authorization:     "Basic " + validToken,
			wantStatus:        http.StatusUnauthorized,
			wantError:         "unauthorized",
			wantServiceCalled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService.getCalled = false
			mockService.requestedID = ""

			req := httptest.NewRequest(
				http.MethodGet,
				"/auth/me",
				nil,
			)

			if tt.authorization != "" {
				req.Header.Set(
					"Authorization",
					tt.authorization,
				)
			}

			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			// HTTPステータスコードの確認
			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"status = %d, want %d",
					recorder.Code,
					tt.wantStatus,
				)
			}

			// Serviceが呼び出されたか確認
			if mockService.getCalled != tt.wantServiceCalled {
				t.Errorf(
					"GetUser called = %v, want %v",
					mockService.getCalled,
					tt.wantServiceCalled,
				)
			}

			// エラーレスポンスの確認
			if tt.wantError != "" {
				var response map[string]string

				if err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				); err != nil {
					t.Fatalf(
						"failed to decode response: %v",
						err,
					)
				}

				if response["error"] != tt.wantError {
					t.Errorf(
						"error = %q, want %q",
						response["error"],
						tt.wantError,
					)
				}

				return
			}

			// 正常レスポンスの確認
			var response dto.UserResponse

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			); err != nil {
				t.Fatalf(
					"failed to decode response: %v",
					err,
				)
			}

			if response.ID != validID {
				t.Errorf(
					"ID = %q, want %q",
					response.ID,
					validID,
				)
			}

			if response.Username != "test_user" {
				t.Errorf(
					"Username = %q, want %q",
					response.Username,
					"test_user",
				)
			}

			// JWTから取得したユーザーIDがServiceに渡されたか
			if mockService.requestedID != validID {
				t.Errorf(
					"requested ID = %q, want %q",
					mockService.requestedID,
					validID,
				)
			}
		})
	}
}
