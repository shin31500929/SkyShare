package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"skyshare/internal/auth"
	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
	"skyshare/internal/storage"
)

// アップロードURL発行 → 画像PUT → 投稿 → 一覧 → 取得 → 削除 を、
// PostgreSQL・ローカルストレージ・JWT認証を通して確認する
func TestPostFlow_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	createUser := func() *model.User {
		user := &model.User{
			Username:    "pt_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12],
			DisplayName: "Post Test User",
		}
		if err := userService.CreateUser(ctx, user); err != nil {
			t.Fatalf("failed to create test user: %v", err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID); err != nil {
				t.Errorf("failed to clean up test user: %v", err)
			}
		})
		return user
	}
	alice := createUser()
	bob := createUser()

	jwtManager, err := auth.NewJWTManager("01234567890123456789012345678901", "skyshare-test", "skyshare-api", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tokenOf := func(u *model.User) string {
		token, err := jwtManager.GenerateAccessToken(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}

	store, err := storage.NewLocalStorage(t.TempDir(), "http://api.test")
	if err != nil {
		t.Fatal(err)
	}
	postHandler := NewPostHandler(service.NewPostService(repository.NewPostRepository(pool), store))
	localHandler := NewLocalUploadHandler(store)

	router := gin.New()
	authed := router.Group("/", middleware.AuthRequired(jwtManager))
	authed.POST("/uploads/presigned-url", postHandler.CreateUploadURL)
	authed.POST("/posts", postHandler.CreatePost)
	authed.GET("/posts", postHandler.ListPosts)
	authed.GET("/posts/:id", postHandler.GetPost)
	authed.DELETE("/posts/:id", postHandler.DeletePost)
	authed.GET("/users/:id/posts", postHandler.ListUserPosts)
	router.PUT(storage.LocalPathPrefix+"*key", localHandler.Upload)
	router.GET(storage.LocalPathPrefix+"*key", localHandler.Serve)

	do := func(method, target, token string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, bytes.NewReader(body))
		if body != nil && headers["Content-Type"] == "" {
			req.Header.Set("Content-Type", "application/json")
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	decode := func(rec *httptest.ResponseRecorder, v any) {
		t.Helper()
		if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
			t.Fatalf("failed to decode %s: %v", rec.Body.String(), err)
		}
	}
	mustJSON := func(v any) []byte {
		b, _ := json.Marshal(v)
		return b
	}

	image := []byte("\xff\xd8\xff\xe0fake-jpeg")

	// 画像をアップロードして投稿する
	createPost := func(u *model.User, caption string) dto.PostResponse {
		t.Helper()
		rec := do(http.MethodPost, "/uploads/presigned-url", tokenOf(u),
			mustJSON(dto.CreateUploadURLRequest{ContentType: "image/jpeg", SizeBytes: int64(len(image))}), nil)
		if rec.Code != http.StatusCreated {
			t.Fatalf("presign: %d %s", rec.Code, rec.Body.String())
		}
		var up dto.UploadURLResponse
		decode(rec, &up)

		// 画像をアップロードする前に投稿すると 422
		rec = do(http.MethodPost, "/posts", tokenOf(u), mustJSON(dto.CreatePostRequest{
			ImageKey: up.ObjectKey, CapturedAt: time.Now(),
		}), nil)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("post before upload: expected 422, got %d %s", rec.Code, rec.Body.String())
		}

		uploadURL, err := url.Parse(up.UploadURL)
		if err != nil {
			t.Fatal(err)
		}
		rec = do(up.Method, uploadURL.RequestURI(), "", image, up.Headers)
		if rec.Code != http.StatusOK {
			t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
		}

		lat, lng := 35.6812, 139.7671
		rec = do(http.MethodPost, "/posts", tokenOf(u), mustJSON(dto.CreatePostRequest{
			ImageKey:   up.ObjectKey,
			Caption:    caption,
			CapturedAt: time.Now().Add(-time.Minute),
			Latitude:   &lat,
			Longitude:  &lng,
		}), nil)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create post: %d %s", rec.Code, rec.Body.String())
		}
		var post dto.PostResponse
		decode(rec, &post)

		// 同じ画像では2回投稿できない
		rec = do(http.MethodPost, "/posts", tokenOf(u), mustJSON(dto.CreatePostRequest{
			ImageKey: up.ObjectKey, CapturedAt: time.Now(),
		}), nil)
		if rec.Code != http.StatusConflict {
			t.Fatalf("duplicate image: expected 409, got %d %s", rec.Code, rec.Body.String())
		}
		return post
	}

	first := createPost(alice, "朝焼け")
	second := createPost(alice, "夕焼け")

	if !first.IsMine || first.Location == nil || first.Author.ID != alice.ID || first.Caption != "朝焼け" {
		t.Fatalf("unexpected created post: %+v", first)
	}
	if !strings.HasPrefix(first.ImageURL, "http://api.test"+storage.LocalPathPrefix) {
		t.Fatalf("unexpected image URL %q", first.ImageURL)
	}

	// 画像を配信できる
	imagePath := strings.TrimPrefix(first.ImageURL, "http://api.test")
	rec := do(http.MethodGet, imagePath, "", nil, nil)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), image) || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("serve image: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}

	// Bobから見ると位置情報は返らない
	rec = do(http.MethodGet, "/posts/"+first.ID, tokenOf(bob), nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("get post: %d %s", rec.Code, rec.Body.String())
	}
	var seenByBob dto.PostResponse
	decode(rec, &seenByBob)
	if seenByBob.IsMine || seenByBob.Location != nil {
		t.Fatalf("location must be hidden from other users: %+v", seenByBob)
	}

	// Aliceの投稿一覧：1件ずつページング（新しい順）
	rec = do(http.MethodGet, "/users/"+alice.ID+"/posts?limit=1", tokenOf(bob), nil, nil)
	var page1 dto.PostListResponse
	decode(rec, &page1)
	if len(page1.Posts) != 1 || page1.Posts[0].ID != second.ID || page1.NextCursor == nil {
		t.Fatalf("unexpected page1: %+v", page1)
	}
	rec = do(http.MethodGet, "/users/"+alice.ID+"/posts?limit=1&cursor="+url.QueryEscape(*page1.NextCursor), tokenOf(bob), nil, nil)
	var page2 dto.PostListResponse
	decode(rec, &page2)
	if len(page2.Posts) != 1 || page2.Posts[0].ID != first.ID || page2.NextCursor != nil {
		t.Fatalf("unexpected page2: %+v", page2)
	}

	// 全体のタイムラインにも並ぶ
	rec = do(http.MethodGet, "/posts?limit=50", tokenOf(bob), nil, nil)
	var timeline dto.PostListResponse
	decode(rec, &timeline)
	found := 0
	for _, p := range timeline.Posts {
		if p.ID == first.ID || p.ID == second.ID {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("timeline should contain both posts: %+v", timeline)
	}

	// 他人の画像キーでは投稿できない
	rec = do(http.MethodPost, "/posts", tokenOf(bob), mustJSON(dto.CreatePostRequest{
		ImageKey: strings.TrimPrefix(imagePath, storage.LocalPathPrefix), CapturedAt: time.Now(),
	}), nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("other user's image: expected 400, got %d %s", rec.Code, rec.Body.String())
	}

	// Bobは削除できない
	rec = do(http.MethodDelete, "/posts/"+first.ID, tokenOf(bob), nil, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("delete by other user: expected 403, got %d", rec.Code)
	}

	// Aliceは削除でき、画像も消える
	rec = do(http.MethodDelete, "/posts/"+first.ID, tokenOf(alice), nil, nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d %s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodGet, "/posts/"+first.ID, tokenOf(alice), nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted post: expected 404, got %d", rec.Code)
	}
	rec = do(http.MethodGet, imagePath, "", nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("deleted image: expected 404, got %d", rec.Code)
	}
	rec = do(http.MethodDelete, "/posts/"+first.ID, tokenOf(alice), nil, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("delete twice: expected 404, got %d", rec.Code)
	}

	// 認証なしは401
	rec = do(http.MethodGet, "/posts", "", nil, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}
