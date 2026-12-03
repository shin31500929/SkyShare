package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"skyshare/internal/domain"
	"skyshare/internal/model"
	"skyshare/internal/service"
)

type fakeOAuthRegistrationService struct {
	user     *model.User
	err      error
	token    string
	username string
}

func (f *fakeOAuthRegistrationService) CompleteRegistration(
	_ context.Context,
	token string,
	username string,
) (*model.User, error) {
	f.token = token
	f.username = username
	return f.user, f.err
}

type fakeAuthTokenIssuer struct {
	tokens *service.TokenPair
	err    error
	userID string
}

func (f *fakeAuthTokenIssuer) IssueTokens(
	_ context.Context,
	userID string,
) (*service.TokenPair, error) {
	f.userID = userID
	return f.tokens, f.err
}

func newOAuthRegistrationTestUser() *model.User {
	now := time.Now().UTC()

	return &model.User{
		ID:          "test-user-id",
		Username:    "test_user",
		DisplayName: "test_user",
		Bio:         "",
		AvatarKey:   "",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func TestOAuthRegistrationHandlerComplete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	user := newOAuthRegistrationTestUser()

	registrationService := &fakeOAuthRegistrationService{
		user: user,
	}

	authService := &fakeAuthTokenIssuer{
		tokens: &service.TokenPair{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
		},
	}

	router := gin.New()
	handler := NewOAuthRegistrationHandler(
		registrationService,
		authService,
	)

	router.POST("/auth/oauth/complete", handler.Complete)

	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/complete",
		strings.NewReader(
			`{"registration_token":"registration-token","username":"test_user"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d: %s",
			response.Code,
			http.StatusCreated,
			response.Body.String(),
		)
	}

	if registrationService.token != "registration-token" {
		t.Fatalf("registration token = %q", registrationService.token)
	}

	if registrationService.username != "test_user" {
		t.Fatalf("username = %q", registrationService.username)
	}

	if authService.userID != user.ID {
		t.Fatalf("issued token user ID = %q, want %q",
			authService.userID,
			user.ID,
		)
	}

	if !strings.Contains(response.Body.String(), `"access_token":"access-token"`) {
		t.Fatal("response does not contain access token")
	}

	if !strings.Contains(response.Body.String(), `"refresh_token":"refresh-token"`) {
		t.Fatal("response does not contain refresh token")
	}
}

func TestOAuthRegistrationHandlerRejectsInvalidInput(t *testing.T) {
	gin.SetMode(gin.TestMode)

	registrationService := &fakeOAuthRegistrationService{
		err: service.ErrInvalidInput,
	}

	authService := &fakeAuthTokenIssuer{}

	router := gin.New()
	router.POST(
		"/auth/oauth/complete",
		NewOAuthRegistrationHandler(registrationService, authService).Complete,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/complete",
		strings.NewReader(
			`{"registration_token":"","username":"test_user"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d",
			response.Code,
			http.StatusBadRequest,
		)
	}

	if authService.userID != "" {
		t.Fatal("tokens must not be issued when registration fails")
	}
}

func TestOAuthRegistrationHandlerRejectsExpiredSession(t *testing.T) {
	gin.SetMode(gin.TestMode)

	registrationService := &fakeOAuthRegistrationService{
		err: domain.ErrOAuthRegistrationSessionExpired,
	}

	authService := &fakeAuthTokenIssuer{}

	router := gin.New()
	router.POST(
		"/auth/oauth/complete",
		NewOAuthRegistrationHandler(registrationService, authService).Complete,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/complete",
		strings.NewReader(
			`{"registration_token":"expired-token","username":"test_user"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d",
			response.Code,
			http.StatusUnauthorized,
		)
	}

	if authService.userID != "" {
		t.Fatal("tokens must not be issued for expired sessions")
	}
}

func TestOAuthRegistrationHandlerRejectsDuplicateUsername(t *testing.T) {
	gin.SetMode(gin.TestMode)

	registrationService := &fakeOAuthRegistrationService{
		err: service.ErrUsernameAlreadyExists,
	}

	authService := &fakeAuthTokenIssuer{}

	router := gin.New()
	router.POST(
		"/auth/oauth/complete",
		NewOAuthRegistrationHandler(registrationService, authService).Complete,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/complete",
		strings.NewReader(
			`{"registration_token":"valid-token","username":"existing_user"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d",
			response.Code,
			http.StatusConflict,
		)
	}
}

func TestOAuthRegistrationHandlerTokenIssuanceFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)

	registrationService := &fakeOAuthRegistrationService{
		user: newOAuthRegistrationTestUser(),
	}

	authService := &fakeAuthTokenIssuer{
		err: errors.New("token issuance failed"),
	}

	router := gin.New()
	router.POST(
		"/auth/oauth/complete",
		NewOAuthRegistrationHandler(registrationService, authService).Complete,
	)

	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/oauth/complete",
		strings.NewReader(
			`{"registration_token":"valid-token","username":"test_user"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d",
			response.Code,
			http.StatusInternalServerError,
		)
	}
}
