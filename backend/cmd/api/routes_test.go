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
	"skyshare/internal/repository"
	"skyshare/internal/service"
)

type stubUserService struct{}

func (stubUserService) CreateUser(context.Context, *model.User) error { return nil }

func (stubUserService) UpdateProfile(_ context.Context, id string, _ service.UpdateProfileInput) (*model.User, error) {
	return &model.User{ID: id, Username: "user_stub", DisplayName: "Stub"}, nil
}

func (stubUserService) GetUser(_ context.Context, id string) (*model.User, error) {
	return &model.User{ID: id, Username: "user_stub", DisplayName: "Stub"}, nil
}

type stubPostService struct{}

func (stubPostService) CreateUploadURL(context.Context, string, string, int64) (*service.UploadURL, error) {
	return &service.UploadURL{}, nil
}
func (stubPostService) CreatePost(context.Context, string, service.CreatePostInput) (*service.PostView, error) {
	return &service.PostView{Post: &model.Post{}}, nil
}
func (stubPostService) GetPost(context.Context, string) (*service.PostView, error) {
	return &service.PostView{Post: &model.Post{}}, nil
}
func (stubPostService) ListPosts(context.Context, string, string, int) (*service.PostPage, error) {
	return &service.PostPage{}, nil
}
func (stubPostService) ListFeed(context.Context, string, string, int) (*service.PostPage, error) {
	return &service.PostPage{}, nil
}
func (stubPostService) ListMapPosts(context.Context, repository.MapBounds) ([]service.PostView, error) {
	return nil, nil
}
func (stubPostService) DeletePost(context.Context, string, string) error { return nil }
func (stubPostService) ListSkyDays(context.Context, string, string, string) ([]service.PostView, error) {
	return nil, nil
}
func (stubPostService) SetReaction(context.Context, string, string, string, bool) ([]model.ReactionSummary, error) {
	return nil, nil
}
func (stubPostService) ListReactions(context.Context, string, []string) (map[string][]model.ReactionSummary, error) {
	return nil, nil
}
func (stubPostService) CurrentTimeSlot(context.Context, *float64, *float64, string) (*service.TimeSlotStatus, error) {
	return &service.TimeSlotStatus{}, nil
}

type stubPushDeviceService struct{}

func (stubPushDeviceService) Register(context.Context, string, service.RegisterPushDeviceInput) error {
	return nil
}
func (stubPushDeviceService) Unregister(context.Context, string, string) error { return nil }

type stubNotificationService struct{}

func (stubNotificationService) GetSettings(context.Context, string) (model.NotificationSettings, error) {
	return model.DefaultNotificationSettings(), nil
}
func (stubNotificationService) UpdateSettings(context.Context, string, service.UpdateNotificationSettingsInput) (model.NotificationSettings, error) {
	return model.DefaultNotificationSettings(), nil
}

type stubFollowService struct{}

func (stubFollowService) Follow(_ context.Context, _, id string) (*model.UserProfile, error) {
	return &model.UserProfile{User: model.User{ID: id}}, nil
}
func (stubFollowService) Unfollow(_ context.Context, _, id string) (*model.UserProfile, error) {
	return &model.UserProfile{User: model.User{ID: id}}, nil
}
func (stubFollowService) GetProfile(_ context.Context, _, id string) (*model.UserProfile, error) {
	return &model.UserProfile{User: model.User{ID: id}}, nil
}
func (stubFollowService) ListFollowers(context.Context, string, string, string, int) (*service.FollowPage, error) {
	return &service.FollowPage{}, nil
}
func (stubFollowService) ListFollowing(context.Context, string, string, string, int) (*service.FollowPage, error) {
	return &service.FollowPage{}, nil
}

func (stubFollowService) SearchUsers(context.Context, string, string, int) ([]*model.UserSearchItem, error) {
	return nil, nil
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
		post:         handler.NewPostHandler(stubPostService{}),
		follow:       handler.NewFollowHandler(stubFollowService{}),
		notification: handler.NewNotificationHandler(stubNotificationService{}),
		pushDevice:   handler.NewPushDeviceHandler(stubPushDeviceService{}),
		authRequired: middleware.AuthRequired(jwtManager),
	})

	userID := "11111111-1111-1111-1111-111111111111"
	otherID := "22222222-2222-2222-2222-222222222222"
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
		{"update me requires authentication", http.MethodPatch, "/auth/me", "", http.StatusUnauthorized},
		{"update me with valid token", http.MethodPatch, "/auth/me", token, http.StatusOK},
		{"public user creation is not exposed", http.MethodPost, "/users", "", http.StatusNotFound},
		{"user lookup stays public", http.MethodGet, "/users/" + userID, "", http.StatusOK},
		{"oauth login is routed", http.MethodPost, "/auth/oauth/unknown", "", http.StatusNotFound},
		{"posts require authentication", http.MethodGet, "/posts", "", http.StatusUnauthorized},
		{"posts with valid token", http.MethodGet, "/posts", token, http.StatusOK},
		{"create post requires authentication", http.MethodPost, "/posts", "", http.StatusUnauthorized},
		{"upload URL requires authentication", http.MethodPost, "/uploads/presigned-url", "", http.StatusUnauthorized},
		{"user posts require authentication", http.MethodGet, "/users/" + userID + "/posts", "", http.StatusUnauthorized},
		{"user posts with valid token", http.MethodGet, "/users/" + userID + "/posts", token, http.StatusOK},
		{"delete post with valid token", http.MethodDelete, "/posts/" + userID, token, http.StatusNoContent},
		{"following feed with valid token", http.MethodGet, "/posts?feed=following", token, http.StatusOK},
		{"unknown feed is rejected", http.MethodGet, "/posts?feed=nearby", token, http.StatusBadRequest},
		{"map requires authentication", http.MethodGet, "/map/posts?min_lat=35&max_lat=36&min_lng=139&max_lng=140", "", http.StatusUnauthorized},
		{"map with valid token", http.MethodGet, "/map/posts?min_lat=35&max_lat=36&min_lng=139&max_lng=140", token, http.StatusOK},
		{"map needs bounds", http.MethodGet, "/map/posts?min_lat=35", token, http.StatusBadRequest},
		{"sky days require authentication", http.MethodGet, "/users/" + otherID + "/sky-days?from=2026-12-01&to=2026-12-31", "", http.StatusUnauthorized},
		{"sky days with valid token", http.MethodGet, "/users/" + otherID + "/sky-days?from=2026-12-01&to=2026-12-31", token, http.StatusOK},
		{"reaction requires authentication", http.MethodPut, "/posts/" + otherID + "/reactions/beautiful", "", http.StatusUnauthorized},
		{"add reaction with valid token", http.MethodPut, "/posts/" + otherID + "/reactions/beautiful", token, http.StatusOK},
		{"remove reaction with valid token", http.MethodDelete, "/posts/" + otherID + "/reactions/beautiful", token, http.StatusOK},
		{"profile requires authentication", http.MethodGet, "/users/" + otherID + "/profile", "", http.StatusUnauthorized},
		{"profile with valid token", http.MethodGet, "/users/" + otherID + "/profile", token, http.StatusOK},
		{"follow requires authentication", http.MethodPut, "/users/" + otherID + "/follow", "", http.StatusUnauthorized},
		{"follow with valid token", http.MethodPut, "/users/" + otherID + "/follow", token, http.StatusOK},
		{"unfollow with valid token", http.MethodDelete, "/users/" + otherID + "/follow", token, http.StatusOK},
		{"followers with valid token", http.MethodGet, "/users/" + otherID + "/followers", token, http.StatusOK},
		{"following with valid token", http.MethodGet, "/users/" + otherID + "/following", token, http.StatusOK},
		{"time slot requires authentication", http.MethodGet, "/time-slots/current", "", http.StatusUnauthorized},
		{"time slot with valid token", http.MethodGet, "/time-slots/current?latitude=35.6&longitude=139.7&time_zone=Asia/Tokyo", token, http.StatusOK},
		{"time slot rejects bad latitude", http.MethodGet, "/time-slots/current?latitude=abc&longitude=139.7", token, http.StatusBadRequest},
		{"notification settings require authentication", http.MethodGet, "/settings/notifications", "", http.StatusUnauthorized},
		{"notification settings with valid token", http.MethodGet, "/settings/notifications", token, http.StatusOK},
		{"update notification settings with valid token", http.MethodPatch, "/settings/notifications", token, http.StatusOK},
		{"user search requires authentication", http.MethodGet, "/search/users?q=sky", "", http.StatusUnauthorized},
		{"user search with valid token", http.MethodGet, "/search/users?q=sky", token, http.StatusOK},
		{"push token requires authentication", http.MethodPut, "/devices/push-token", "", http.StatusUnauthorized},
		{"register push token with valid token", http.MethodPut, "/devices/push-token", token, http.StatusNoContent},
		{"unregister push token with valid token", http.MethodDelete, "/devices/push-token", token, http.StatusNoContent},
		{"local uploads are off unless STORAGE_DRIVER=local", http.MethodGet, "/uploads/local/x.jpg", "", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.method == http.MethodPost || tt.method == http.MethodPatch || tt.method == http.MethodPut || (tt.method == http.MethodDelete && strings.HasPrefix(tt.path, "/devices/")) {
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

func TestRegisterRoutes_BodyLimit(t *testing.T) {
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
		post:         handler.NewPostHandler(stubPostService{}),
		follow:       handler.NewFollowHandler(stubFollowService{}),
		notification: handler.NewNotificationHandler(stubNotificationService{}),
		pushDevice:   handler.NewPushDeviceHandler(stubPushDeviceService{}),
		authRequired: middleware.AuthRequired(jwtManager),
	})

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(strings.Repeat("a", 1<<20+1)))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}
}

func TestStorageFromEnv(t *testing.T) {
	t.Setenv("STORAGE_DRIVER", "")
	t.Setenv("LOCAL_STORAGE_DIR", t.TempDir())
	store, local, err := storageFromEnv()
	if err != nil || store == nil || local == nil {
		t.Fatalf("local storage should be the default: %v", err)
	}

	t.Setenv("STORAGE_DRIVER", "r2")
	if _, _, err := storageFromEnv(); err == nil {
		t.Fatal("r2 without credentials should fail")
	}
	t.Setenv("R2_ACCOUNT_ID", "a")
	t.Setenv("R2_ACCESS_KEY_ID", "b")
	t.Setenv("R2_SECRET_ACCESS_KEY", "c")
	t.Setenv("R2_BUCKET", "d")
	store, local, err = storageFromEnv()
	if err != nil || store == nil || local != nil {
		t.Fatalf("r2 storage: %v", err)
	}

	t.Setenv("STORAGE_DRIVER", "s3")
	if _, _, err := storageFromEnv(); err == nil {
		t.Fatal("unknown driver should fail")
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
