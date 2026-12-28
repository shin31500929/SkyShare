package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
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

// 地図には公開した投稿だけが出て、他人には正確な位置を返さない。
// おすそわけの相手は、相互フォローで通知をオンにしている人だけから選ぶ。
func TestMapAndOsusowake_PostgreSQLIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	pool, userService := setupUserIntegrationTest(t)
	ctx := context.Background()

	newUser := func() string {
		u := &model.User{Username: "mp_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12], DisplayName: "地図"}
		if err := userService.CreateUser(ctx, u); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", u.ID) })
		return u.ID
	}
	author := newUser()
	posts := repository.NewPostRepository(pool)
	now := time.Now().UTC().Truncate(time.Second)
	sun := now.Add(17*time.Second + 300*time.Millisecond)

	// 太平洋の真ん中（日付変更線の近く）を使い、ほかのデータと混ざらないようにする
	lat, lng := -48.8767, 179.99
	create := func(sharing string, mapLat, mapLng float64, slot string) *model.Post {
		p := &model.Post{
			UserID: author, ImageKey: "posts/" + author + "/" + uuid.NewString() + ".jpg", CapturedAt: now,
			Latitude: &lat, Longitude: &lng, TimeSlot: slot, SlotDate: "2026-12-28", TimeZone: "Asia/Tokyo",
			SunriseAt: &sun, SunsetAt: &sun, LocationSharing: sharing,
		}
		if sharing != model.LocationPrivate {
			p.MapLatitude, p.MapLongitude = &mapLat, &mapLng
		}
		if err := posts.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	first := create(model.LocationApproximate, -48.87, -179.995, "day")
	create(model.LocationPrivate, 0, 0, "evening")
	exact := create(model.LocationExact, lat, lng, "night")
	old := create(model.LocationExact, lat, lng, "morning")
	if _, err := pool.Exec(ctx, "UPDATE posts SET created_at = now() - interval '8 days' WHERE id = $1", old.ID); err != nil {
		t.Fatal(err)
	}

	store, err := storage.NewLocalStorage(t.TempDir(), "http://api.test")
	if err != nil {
		t.Fatal(err)
	}
	h := NewPostHandler(service.NewPostService(posts, store))
	list := func(viewer, query string) []dto.PostResponse {
		t.Helper()
		router := gin.New()
		router.GET("/map/posts", func(c *gin.Context) { c.Set(middleware.UserIDContextKey, viewer) }, h.ListMapPosts)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/map/posts?"+query, nil))
		var res dto.MapPostsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		return res.Posts
	}

	// 日付変更線をまたぐ範囲：非公開と1週間より古い投稿は出ない
	const wrapped = "min_lat=-49&max_lat=-48&min_lng=179.9&max_lng=-179.9"
	got := list(uuid.NewString(), wrapped)
	if len(got) != 2 || got[0].ID != exact.ID || got[1].ID != first.ID {
		t.Fatalf("unexpected posts: %+v", got)
	}
	if got[0].Location != nil || got[1].Location != nil {
		t.Fatal("exact location must not be returned to others")
	}
	if got[0].MapLocation.Approximate || !got[1].MapLocation.Approximate || got[1].MapLocation.Longitude != -179.995 {
		t.Fatalf("unexpected map locations: %+v %+v", got[0].MapLocation, got[1].MapLocation)
	}
	if got[0].SunriseAt.Second() != 0 || got[0].SunsetAt.Nanosecond() != 0 {
		t.Fatalf("sun times should be rounded for others: %v", got[0].SunriseAt)
	}
	if mine := list(author, wrapped); mine[0].Location == nil || !mine[0].SunriseAt.Equal(sun) {
		t.Fatalf("the author should see exact values: %+v", mine[0])
	}
	if west := list(author, "min_lat=-49&max_lat=-48&min_lng=179&max_lng=180"); len(west) != 1 || west[0].ID != exact.ID {
		t.Fatalf("unexpected posts in the western half: %+v", west)
	}

	// --- おすそわけ ---
	devices := repository.NewPushDeviceRepository(pool)
	settings := repository.NewNotificationSettingsRepository(pool)
	follow := func(a, b string) {
		if _, err := pool.Exec(ctx, "INSERT INTO follows (follower_id, following_id) VALUES ($1, $2)", a, b); err != nil {
			t.Fatal(err)
		}
	}
	friend := func(followsAuthor, followedBack, enabled bool) string {
		id := newUser()
		if followsAuthor {
			follow(id, author)
		}
		if followedBack {
			follow(author, id)
		}
		if !enabled {
			if err := settings.Save(ctx, id, model.NotificationSettings{TimeSlots: true, Osusowake: false}); err != nil {
				t.Fatal(err)
			}
		}
		if err := devices.Upsert(ctx, &model.PushDevice{UserID: id, Token: "ExponentPushToken[" + id + "]", Platform: "ios", TimeZone: "Asia/Tokyo"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	var mutual []string
	for range 5 {
		mutual = append(mutual, friend(true, true, true))
	}
	friend(true, false, true) // 片思い
	friend(false, true, true) // 片思われ
	friend(true, true, false) // 通知オフ

	candidates, err := devices.ListOsusowakeCandidates(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	var candidateIDs []string
	for _, c := range candidates {
		if !c.QuietHours || c.TimeZone != "Asia/Tokyo" {
			t.Fatalf("unexpected candidate: %+v", c)
		}
		candidateIDs = append(candidateIDs, c.UserID)
	}
	slices.Sort(candidateIDs)
	slices.Sort(mutual)
	if !slices.Equal(candidateIDs, mutual) {
		t.Fatalf("only mutual followers with notifications on: got %v, want %v", candidateIDs, mutual)
	}

	// 同じ枠の2回目の投稿では知らせない
	again := create(model.LocationPrivate, 0, 0, "day")
	if picked, err := devices.ListOsusowakeCandidates(ctx, again.ID); err != nil || len(picked) != 0 {
		t.Fatalf("second post in a slot should not notify: %d, %v", len(picked), err)
	}
}
