package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"skyshare/internal/auth"
	"skyshare/internal/handler"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/oauth"
	"skyshare/internal/service"
)

type stubUserService struct{}

func (stubUserService) CreateUser(context.Context, *model.User) error { return nil }

func (stubUserService) GetUser(_ context.Context, id string) (*model.User, error) {
	return &model.User{ID: id, Username: "user_stub", DisplayName: "Stub"}, nil
}

type stubAuthService struct{}

func (stubAuthService) Refresh(context.Context, string) (*service.TokenPair, error) {
	return &service.TokenPair{}, nil
}
func (stubAuthService) Logout(context.Context, string) error { return nil }

type stubOAuthService struct{}

func (stubOAuthService) Login(context.Context, string, oauth.Credential, string) (*service.LoginResult, error) {
	return nil, service.ErrUnsupportedProvider
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	jwtManager, err := auth.NewJWTManager("01234567890123456789012345678901", "skyshare", "skyshare-api", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	router := gin.New()
	registerRoutes(router, routeHandlers{
		user:         handler.NewUserHandler(stubUserService{}),
		auth:         handler.NewAuthHandler(stubAuthService{}),
		oauth:        handler.NewOAuthHandler(stubOAuthService{}),
		authRequired: middleware.AuthRequired(jwtManager),
	})

	userID := "11111111-1111-1111-1111-111111111111"
	token, err := jwtManager.GenerateAccessToken(userID)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		method string
		path   string
		token  string
		status int
	}{
		{"me requires authentication", http.MethodGet, "/auth/me", "", http.StatusUnauthorized},
		{"me rejects invalid token", http.MethodGet, "/auth/me", "invalid", http.StatusUnauthorized},
		{"me with valid token", http.MethodGet, "/auth/me", token, http.StatusOK},
		{"public user creation is not exposed", http.MethodPost, "/users", "", http.StatusNotFound},
		{"user lookup stays public", http.MethodGet, "/users/" + userID, "", http.StatusOK},
		{"oauth login is routed", http.MethodPost, "/auth/oauth/unknown", "", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.method == http.MethodPost {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader("{}"))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("expected %d, got %d: %s", tt.status, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestListFromEnv(t *testing.T) {
	t.Setenv("TEST_LIST", " a, ,b ,")
	got := listFromEnv("TEST_LIST")
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("unexpected list: %q", got)
	}
}

func TestOAuthProvidersFromEnv(t *testing.T) {
	t.Setenv("GOOGLE_CLIENT_IDS", "g1,g2")
	t.Setenv("APPLE_CLIENT_IDS", "")
	t.Setenv("X_CLIENT_ID", "x1")

	providers, err := oauthProvidersFromEnv()
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, p := range providers {
		names = append(names, p.Name())
	}
	if len(names) != 2 || names[0] != oauth.ProviderGoogle || names[1] != oauth.ProviderX {
		t.Fatalf("unexpected providers: %v", names)
	}
}
