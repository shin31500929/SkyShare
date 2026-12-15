package handler

import (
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

// フォロー → プロフィール → フォロワー/フォロー中一覧 → フォロー中タイムライン → 解除 を、
// PostgreSQL・JWT認証を通して確認する
func TestFollowFlow_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	createUser := func(name string) *model.User {
		user := &model.User{
			Username:    "ft_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12],
			DisplayName: name,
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
	alice := createUser("Alice")
	bob := createUser("Bob")
	carol := createUser("Carol")

	// タイムライン確認用に各ユーザーの投稿をDBへ直接入れる
	createPost := func(u *model.User) string {
		var id string
		err := pool.QueryRow(ctx,
			`INSERT INTO posts (user_id, image_key, captured_at) VALUES ($1, $2, now()) RETURNING id::text`,
			u.ID, "posts/"+u.ID+"/"+uuid.NewString()+".jpg",
		).Scan(&id)
		if err != nil {
			t.Fatalf("failed to create post: %v", err)
		}
		return id
	}
	alicePost := createPost(alice)
	bobPost := createPost(bob)
	carolPost := createPost(carol)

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
	followHandler := NewFollowHandler(service.NewFollowService(repository.NewFollowRepository(pool)))
	postHandler := NewPostHandler(service.NewPostService(repository.NewPostRepository(pool), store))

	router := gin.New()
	authed := router.Group("/", middleware.AuthRequired(jwtManager))
	authed.GET("/posts", postHandler.ListPosts)
	authed.GET("/users/:id/profile", followHandler.GetProfile)
	authed.PUT("/users/:id/follow", followHandler.Follow)
	authed.DELETE("/users/:id/follow", followHandler.Unfollow)
	authed.GET("/users/:id/followers", followHandler.ListFollowers)
	authed.GET("/users/:id/following", followHandler.ListFollowing)

	do := func(method, target string, u *model.User) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, target, nil)
		if u != nil {
			req.Header.Set("Authorization", "Bearer "+tokenOf(u))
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
	follow := func(method string, from, to *model.User) dto.UserProfileResponse {
		t.Helper()
		rec := do(method, "/users/"+to.ID+"/follow", from)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s follow: %d %s", method, rec.Code, rec.Body.String())
		}
		var p dto.UserProfileResponse
		decode(rec, &p)
		return p
	}
	feedIDs := func(u *model.User) map[string]bool {
		t.Helper()
		rec := do(http.MethodGet, "/posts?feed=following&limit=50", u)
		if rec.Code != http.StatusOK {
			t.Fatalf("feed: %d %s", rec.Code, rec.Body.String())
		}
		var list dto.PostListResponse
		decode(rec, &list)
		ids := map[string]bool{}
		for _, p := range list.Posts {
			ids[p.ID] = true
		}
		return ids
	}

	// 誰もフォローしていなければ、フォロー中タイムラインは自分の投稿だけ
	if ids := feedIDs(alice); !ids[alicePost] || ids[bobPost] || ids[carolPost] {
		t.Fatalf("feed before follow: %v", ids)
	}

	// AliceがBobをフォロー（2回目も200で、数は増えない）
	p := follow(http.MethodPut, alice, bob)
	if !p.IsFollowing || p.IsFollowedBy || p.FollowerCount != 1 || p.IsMe || p.ID != bob.ID {
		t.Fatalf("unexpected profile after follow: %+v", p)
	}
	if p = follow(http.MethodPut, alice, bob); p.FollowerCount != 1 {
		t.Fatalf("follow must be idempotent: %+v", p)
	}
	follow(http.MethodPut, carol, bob)
	follow(http.MethodPut, bob, alice)

	// Bobのプロフィール（Aliceから見る）
	rec := do(http.MethodGet, "/users/"+bob.ID+"/profile", alice)
	var bobProfile dto.UserProfileResponse
	decode(rec, &bobProfile)
	if rec.Code != http.StatusOK || bobProfile.FollowerCount != 2 || bobProfile.FollowingCount != 1 ||
		!bobProfile.IsFollowing || !bobProfile.IsFollowedBy || bobProfile.DisplayName != "Bob" {
		t.Fatalf("unexpected bob profile: %d %+v", rec.Code, bobProfile)
	}

	// 自分のプロフィール
	rec = do(http.MethodGet, "/users/"+alice.ID+"/profile", alice)
	var me dto.UserProfileResponse
	decode(rec, &me)
	if !me.IsMe || me.IsFollowing || me.FollowerCount != 1 || me.FollowingCount != 1 {
		t.Fatalf("unexpected own profile: %+v", me)
	}

	// フォロータイムラインにBobの投稿が入り、Carolの投稿は入らない
	if ids := feedIDs(alice); !ids[alicePost] || !ids[bobPost] || ids[carolPost] {
		t.Fatalf("feed after follow: %v", ids)
	}

	// Bobのフォロワー一覧：新しい順（Carol → Alice）に1件ずつ
	rec = do(http.MethodGet, "/users/"+bob.ID+"/followers?limit=1", alice)
	var page1 dto.FollowListResponse
	decode(rec, &page1)
	if rec.Code != http.StatusOK || len(page1.Users) != 1 || page1.Users[0].ID != carol.ID || page1.NextCursor == nil {
		t.Fatalf("unexpected followers page1: %d %+v", rec.Code, page1)
	}
	if page1.Users[0].IsFollowing || page1.Users[0].IsMe {
		t.Fatalf("alice does not follow carol: %+v", page1.Users[0])
	}
	rec = do(http.MethodGet, "/users/"+bob.ID+"/followers?limit=1&cursor="+url.QueryEscape(*page1.NextCursor), alice)
	var page2 dto.FollowListResponse
	decode(rec, &page2)
	if len(page2.Users) != 1 || page2.Users[0].ID != alice.ID || !page2.Users[0].IsMe || page2.NextCursor != nil {
		t.Fatalf("unexpected followers page2: %+v", page2)
	}

	// Aliceのフォロー中一覧
	rec = do(http.MethodGet, "/users/"+alice.ID+"/following", carol)
	var following dto.FollowListResponse
	decode(rec, &following)
	if len(following.Users) != 1 || following.Users[0].ID != bob.ID || !following.Users[0].IsFollowing {
		t.Fatalf("unexpected following: %+v", following)
	}

	// フォロワーがいれば配列、0人なら空配列（nullではない）
	rec = do(http.MethodGet, "/users/"+alice.ID+"/followers", carol)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"users":[{`) {
		t.Fatalf("followers of alice: %d %s", rec.Code, rec.Body.String())
	}
	rec = do(http.MethodGet, "/users/"+carol.ID+"/followers", alice)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"users":[]`) {
		t.Fatalf("empty followers: %d %s", rec.Code, rec.Body.String())
	}

	// 解除（2回目も200）
	if p = follow(http.MethodDelete, alice, bob); p.IsFollowing || p.FollowerCount != 1 {
		t.Fatalf("unexpected profile after unfollow: %+v", p)
	}
	follow(http.MethodDelete, alice, bob)
	if ids := feedIDs(alice); ids[bobPost] {
		t.Fatalf("feed after unfollow still has bob: %v", ids)
	}

	// エラー
	missing := uuid.NewString()
	cases := []struct {
		name   string
		method string
		path   string
		user   *model.User
		status int
	}{
		{"self follow", http.MethodPut, "/users/" + alice.ID + "/follow", alice, http.StatusBadRequest},
		{"follow unknown user", http.MethodPut, "/users/" + missing + "/follow", alice, http.StatusNotFound},
		{"unfollow unknown user", http.MethodDelete, "/users/" + missing + "/follow", alice, http.StatusNotFound},
		{"profile of unknown user", http.MethodGet, "/users/" + missing + "/profile", alice, http.StatusNotFound},
		{"followers of unknown user", http.MethodGet, "/users/" + missing + "/followers", alice, http.StatusNotFound},
		{"invalid user ID", http.MethodPut, "/users/abc/follow", alice, http.StatusBadRequest},
		{"invalid cursor", http.MethodGet, "/users/" + bob.ID + "/followers?cursor=xyz", alice, http.StatusBadRequest},
		{"follow without login", http.MethodPut, "/users/" + bob.ID + "/follow", nil, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		if rec := do(tc.method, tc.path, tc.user); rec.Code != tc.status {
			t.Errorf("%s: expected %d, got %d %s", tc.name, tc.status, rec.Code, rec.Body.String())
		}
	}
}
