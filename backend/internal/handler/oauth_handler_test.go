package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"skyshare/internal/handler/dto"
	"skyshare/internal/model"
	"skyshare/internal/oauth"
	"skyshare/internal/service"
)

type fakeOAuthService struct {
	provider    string
	credential  oauth.Credential
	displayName string
	result      *service.LoginResult
	err         error
}

func (f *fakeOAuthService) Login(
	_ context.Context,
	provider string,
	credential oauth.Credential,
	displayName string,
) (*service.LoginResult, error) {
	f.provider, f.credential, f.displayName = provider, credential, displayName
	return f.result, f.err
}

func newOAuthTestRouter(svc OAuthService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/auth/oauth/:provider", NewOAuthHandler(svc).Login)
	return router
}

func TestOAuthHandlerLogin(t *testing.T) {
	svc := &fakeOAuthService{
		result: &service.LoginResult{
			Tokens:    &service.TokenPair{AccessToken: "access", RefreshToken: "refresh"},
			User:      &model.User{ID: "user-id", Username: "user_abc", DisplayName: "Sky"},
			IsNewUser: true,
		},
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/google",
		strings.NewReader(`{"id_token":"token","nonce":"n","display_name":"Sky"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	newOAuthTestRouter(svc).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.provider != "google" || svc.credential.IDToken != "token" || svc.credential.Nonce != "n" || svc.displayName != "Sky" {
		t.Errorf("unexpected service call: %+v", svc)
	}

	var resp dto.LoginResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.AccessToken != "access" || resp.RefreshToken != "refresh" || !resp.IsNewUser || resp.User.ID != "user-id" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestOAuthHandlerLoginErrors(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{"invalid json", `{`, nil, http.StatusBadRequest},
		{"unsupported provider", `{}`, service.ErrUnsupportedProvider, http.StatusNotFound},
		{"invalid credential", `{"id_token":"x"}`, oauth.ErrInvalidCredential, http.StatusUnauthorized},
		{"provider unavailable", `{"id_token":"x"}`, oauth.ErrProviderUnavailable, http.StatusBadGateway},
		{"internal error", `{"id_token":"x"}`, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeOAuthService{err: tt.err}
			req := httptest.NewRequest(http.MethodPost, "/auth/oauth/google", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			newOAuthTestRouter(svc).ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("expected %d, got %d: %s", tt.status, rec.Code, rec.Body.String())
			}
		})
	}
}
