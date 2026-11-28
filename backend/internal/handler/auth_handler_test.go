package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"skyshare/internal/domain"
	"skyshare/internal/service"
)

type fakeAuthService struct {
	tokens  *service.TokenPair
	err     error
	refresh string
	logout  string
}

func (f *fakeAuthService) Refresh(_ context.Context, rawToken string) (*service.TokenPair, error) {
	f.refresh = rawToken
	return f.tokens, f.err
}

func (f *fakeAuthService) Logout(_ context.Context, rawToken string) error {
	f.logout = rawToken
	return f.err
}

func TestAuthHandlerRefresh(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeAuthService{
		tokens: &service.TokenPair{AccessToken: "access", RefreshToken: "refresh"},
	}
	router := gin.New()
	router.POST("/auth/refresh", NewAuthHandler(service).Refresh)
	request := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"old"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK || service.refresh != "old" {
		t.Fatalf("status = %d, refresh token = %q", response.Code, service.refresh)
	}
}

func TestAuthHandlerRefreshRejectsReusedToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeAuthService{err: domain.ErrRefreshTokenReuse}
	router := gin.New()
	router.POST("/auth/refresh", NewAuthHandler(service).Refresh)
	request := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"old"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestAuthHandlerLogout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &fakeAuthService{}
	router := gin.New()
	router.POST("/auth/logout", NewAuthHandler(service).Logout)
	request := httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(`{"refresh_token":"old"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent || service.logout != "old" {
		t.Fatalf("status = %d, logout token = %q", response.Code, service.logout)
	}
}
