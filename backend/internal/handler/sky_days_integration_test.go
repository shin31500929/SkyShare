package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"skyshare/internal/handler/dto"
	"skyshare/internal/middleware"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/service"
	"skyshare/internal/storage"
)

func TestSkyDaysReactionsAndMemories_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()
	newUser := func() string {
		u := &model.User{Username: "sd_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12], DisplayName: "空"}
		if err := userService.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", u.ID) })
		return u.ID
	}
	author, viewer := newUser(), newUser()
	repo := repository.NewPostRepository(pool)
	store, err := storage.NewLocalStorage(t.TempDir(), "http://api.test")
	if err != nil {
		t.Fatal(err)
	}
	h := NewPostHandler(service.NewPostService(repo, store))

	call := func(userID, method, path, body string, out any) int {
		t.Helper()
		router := gin.New()
		router.Use(func(c *gin.Context) { c.Set(middleware.UserIDContextKey, userID) })
		router.POST("/posts", h.CreatePost)
		router.GET("/posts/:id", h.GetPost)
		router.GET("/users/:id/posts", h.ListUserPosts)
		router.GET("/users/:id/sky-days", h.ListSkyDays)
		router.PUT("/posts/:id/reactions/:kind", h.AddReaction)
		router.DELETE("/posts/:id/reactions/:kind", h.RemoveReaction)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
		if out != nil && rec.Code < 300 {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatalf("%s: %v", rec.Body.String(), err)
			}
		}
		return rec.Code
	}

	// --- 投稿すると写真の色が付く ---
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range 1600 {
		img.Set(i%40, i/40, color.RGBA{0x3C, 0x8C, 0xDC, 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	publish := func(data []byte) dto.PostResponse {
		key := "posts/" + author + "/" + uuid.NewString() + ".png"
		if err := store.Write(key, bytes.NewReader(data), int64(len(data))); err != nil {
			t.Fatal(err)
		}
		var post dto.PostResponse
		body := `{"image_key":"` + key + `","captured_at":"` + time.Now().UTC().Format(time.RFC3339) + `"}`
		if code := call(author, http.MethodPost, "/posts", body, &post); code != http.StatusCreated {
			t.Fatalf("create: %d", code)
		}
		return post
	}
	colored := publish(buf.Bytes())
	if colored.SkyColor == nil || *colored.SkyColor != "#3C8CDC" {
		t.Fatalf("unexpected color: %v", colored.SkyColor)
	}
	// 読めない画像でも投稿はできる
	if broken := publish([]byte("not an image")); broken.SkyColor != nil {
		t.Fatalf("unexpected color: %v", *broken.SkyColor)
	}

	// --- リアクション ---
	path := "/posts/" + colored.ID + "/reactions/"
	var res dto.ReactionsResponse
	for range 2 { // 2回付けても1件のまま
		if code := call(viewer, http.MethodPut, path+"same_sky", "", &res); code != http.StatusOK {
			t.Fatalf("react: %d", code)
		}
	}
	call(author, http.MethodPut, path+"beautiful", "", nil)
	call(author, http.MethodPut, path+"same_sky", "", nil)
	var post dto.PostResponse
	call(viewer, http.MethodGet, "/posts/"+colored.ID, "", &post)
	want := []dto.ReactionResponse{{Kind: "beautiful", Count: 1}, {Kind: "same_sky", Count: 2, Reacted: true}}
	if len(post.Reactions) != 2 || post.Reactions[0] != want[0] || post.Reactions[1] != want[1] {
		t.Fatalf("got %+v, want %+v", post.Reactions, want)
	}
	var list dto.PostListResponse
	call(author, http.MethodGet, "/users/"+author+"/posts", "", &list)
	if len(list.Posts) != 2 || len(list.Posts[0].Reactions) != 0 || len(list.Posts[1].Reactions) != 2 || !list.Posts[1].Reactions[0].Reacted {
		t.Fatalf("unexpected list: %+v", list.Posts)
	}
	call(viewer, http.MethodDelete, path+"same_sky", "", &res)
	if len(res.Reactions) != 2 || res.Reactions[1].Count != 1 || res.Reactions[1].Reacted {
		t.Fatalf("after removing: %+v", res.Reactions)
	}
	if code := call(viewer, http.MethodPut, path+"boo", "", nil); code != http.StatusBadRequest {
		t.Fatalf("unknown reaction: %d", code)
	}
	if code := call(viewer, http.MethodPut, "/posts/"+uuid.NewString()+"/reactions/healing", "", nil); code != http.StatusNotFound {
		t.Fatalf("missing post: %d", code)
	}

	// --- 1日ごとの空 ---
	create := func(date, slot, skyColor string) string {
		p := &model.Post{
			UserID: author, ImageKey: "posts/" + author + "/" + uuid.NewString() + ".jpg", CapturedAt: time.Now(),
			TimeSlot: slot, SlotDate: date, TimeZone: "Asia/Tokyo", LocationSharing: model.LocationPrivate, SkyColor: skyColor,
		}
		if err := repo.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	create("2025-11-30", "day", "")
	create("2025-12-01", "morning", "#EFA38D")
	create("2025-12-01", "day", "#5B9FDC")
	newest := create("2025-12-01", "day", "#CBE4F3") // 撮り直し
	create("2025-12-31", "night", "")
	create("2026-01-01", "day", "")

	var days dto.SkyDaysResponse
	if code := call(viewer, http.MethodGet, "/users/"+author+"/sky-days?from=2025-12-01&to=2025-12-31", "", &days); code != http.StatusOK {
		t.Fatalf("sky days: %d", code)
	}
	if len(days.Days) != 2 || days.Days[0].Date != "2025-12-01" || len(days.Days[0].Slots) != 2 || days.Days[1].Slots[0].Color != nil {
		t.Fatalf("unexpected days: %+v", days.Days)
	}
	if s := days.Days[0].Slots[1]; s.PostID != newest || *s.Color != "#CBE4F3" {
		t.Fatalf("the newest post should represent the slot: %+v", s)
	}
	for _, q := range []string{"", "from=2025-12-01", "from=2025-12-31&to=2025-12-01", "from=2025-01-01&to=2025-12-31", "from=12/1&to=12/2"} {
		if code := call(viewer, http.MethodGet, "/users/"+author+"/sky-days?"+q, "", nil); code != http.StatusBadRequest {
			t.Fatalf("%q: %d", q, code)
		}
	}

	// --- 1年前の空を知らせる端末 ---
	devices := repository.NewPushDeviceRepository(pool)
	settings := repository.NewNotificationSettingsRepository(pool)
	if err := devices.Upsert(ctx, &model.PushDevice{UserID: author, Token: "ExponentPushToken[" + author + "]", Platform: "ios", TimeZone: "Asia/Tokyo"}); err != nil {
		t.Fatal(err)
	}
	find := func() *model.MemoryDevice {
		found, err := devices.ListMemoryDevices(ctx, "2025-11-29", "2025-12-03")
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range found {
			if d.UserID == author {
				return d
			}
		}
		return nil
	}
	if d := find(); d == nil || strings.Join(d.Dates, ",") != "2025-11-30,2025-12-01" {
		t.Fatalf("unexpected memory device: %+v", d)
	}
	for want := range 2 {
		if first, err := devices.MarkDelivered(ctx, author, "memory", "2026-12-01"); err != nil || first != (want == 0) {
			t.Fatalf("delivery %d: %v %v", want, first, err)
		}
	}
	if err := settings.Save(ctx, author, model.NotificationSettings{TimeSlots: true, Osusowake: true, QuietHours: true}); err != nil {
		t.Fatal(err)
	}
	if d := find(); d != nil {
		t.Fatalf("memories are off: %+v", d)
	}
}
