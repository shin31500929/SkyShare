package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"skyshare/internal/domain"
	"skyshare/internal/model"
	"skyshare/internal/repository"
	"skyshare/internal/sky"
	"skyshare/internal/storage"
	"skyshare/internal/weather"
)

const (
	postTestUserID  = "11111111-1111-1111-1111-111111111111"
	postTestOtherID = "99999999-9999-9999-9999-999999999999"
	postTestKey     = "posts/" + postTestUserID + "/22222222-2222-2222-2222-222222222222.jpg"
)

type fakeStorage struct {
	objects map[string]int64
	images  map[string][]byte
	deleted []string
}

func (f *fakeStorage) PresignUpload(_ context.Context, key, contentType string, size int64, expires time.Duration) (*storage.PresignedUpload, error) {
	return &storage.PresignedUpload{URL: "https://upload.example/" + key, Method: "PUT", Headers: map[string]string{"Content-Type": contentType}, ExpiresAt: time.Now().Add(expires)}, nil
}
func (f *fakeStorage) Stat(_ context.Context, key string) (*storage.ObjectInfo, error) {
	size, ok := f.objects[key]
	if !ok {
		return nil, storage.ErrObjectNotFound
	}
	return &storage.ObjectInfo{Size: size}, nil
}
func (f *fakeStorage) Read(_ context.Context, key string, _ int64) ([]byte, error) {
	data, ok := f.images[key]
	if !ok {
		return nil, storage.ErrObjectNotFound
	}
	return data, nil
}
func (f *fakeStorage) Delete(_ context.Context, key string) error {
	f.deleted = append(f.deleted, key)
	return nil
}
func (f *fakeStorage) URL(_ context.Context, key string) (string, error) {
	return "https://img.example/" + key, nil
}

type fakePostRepo struct {
	created   *model.Post
	listed    repository.PostListFilter
	listPosts []*model.Post
	mapBounds repository.MapBounds
	mapSince  time.Time
	deleteRes struct {
		key     string
		deleted bool
		err     error
	}
}

func (f *fakePostRepo) Create(_ context.Context, post *model.Post) error {
	post.ID = "33333333-3333-3333-3333-333333333333"
	post.CreatedAt = time.Now()
	f.created = post
	return nil
}
func (f *fakePostRepo) FindByID(_ context.Context, id string) (*model.Post, error) {
	return nil, domain.ErrPostNotFound
}
func (f *fakePostRepo) List(_ context.Context, filter repository.PostListFilter) ([]*model.Post, error) {
	f.listed = filter
	if len(f.listPosts) > filter.Limit {
		return f.listPosts[:filter.Limit], nil
	}
	return f.listPosts, nil
}
func (f *fakePostRepo) ListOnMap(_ context.Context, b repository.MapBounds, since time.Time, _ int) ([]*model.Post, error) {
	f.mapBounds, f.mapSince = b, since
	return f.listPosts, nil
}
func (f *fakePostRepo) ListSkyDays(context.Context, string, string, string) ([]*model.Post, error) {
	return f.listPosts, nil
}
func (f *fakePostRepo) SetReaction(context.Context, string, string, string, bool) error { return nil }
func (f *fakePostRepo) ListReactions(context.Context, []string, string) (map[string][]model.ReactionSummary, error) {
	return nil, nil
}
func (f *fakePostRepo) DeleteOwned(_ context.Context, id, userID string) (string, bool, error) {
	return f.deleteRes.key, f.deleteRes.deleted, f.deleteRes.err
}

func newTestPostService() (*PostService, *fakePostRepo, *fakeStorage) {
	repo := &fakePostRepo{}
	store := &fakeStorage{objects: map[string]int64{postTestKey: 1000}}
	svc := NewPostService(repo, store)
	return svc, repo, store
}

func ptr(v float64) *float64 { return &v }

func TestPostService_CreateUploadURL(t *testing.T) {
	svc, _, _ := newTestPostService()
	ctx := context.Background()

	up, err := svc.CreateUploadURL(ctx, postTestUserID, "image/jpeg", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(up.ObjectKey, "posts/"+postTestUserID+"/") || !strings.HasSuffix(up.ObjectKey, ".jpg") || !storage.ValidKey(up.ObjectKey) {
		t.Fatalf("unexpected key %q", up.ObjectKey)
	}

	cases := []struct {
		name string
		ct   string
		size int64
	}{
		{"gif is rejected", "image/gif", 1000},
		{"heic is rejected", "image/heic", 1000},
		{"empty", "image/jpeg", 0},
		{"too large", "image/jpeg", MaxImageBytes + 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.CreateUploadURL(ctx, postTestUserID, tc.ct, tc.size); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected invalid input, got %v", err)
			}
		})
	}
}

func TestPostService_CreatePost(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

	valid := func() CreatePostInput {
		return CreatePostInput{
			ImageKey:   postTestKey,
			Caption:    "  きれいな夕焼け  ",
			CapturedAt: now.Add(-10 * time.Minute),
			Latitude:   ptr(35.68),
			Longitude:  ptr(139.76),
		}
	}

	t.Run("success", func(t *testing.T) {
		svc, repo, _ := newTestPostService()
		svc.now = func() time.Time { return now }
		view, err := svc.CreatePost(context.Background(), postTestUserID, valid())
		if err != nil {
			t.Fatal(err)
		}
		if repo.created.Caption != "きれいな夕焼け" || repo.created.UserID != postTestUserID {
			t.Fatalf("unexpected post %+v", repo.created)
		}
		if view.ImageURL != "https://img.example/"+postTestKey {
			t.Fatalf("unexpected url %q", view.ImageURL)
		}
	})

	invalid := map[string]func(*CreatePostInput){
		"other user's image": func(in *CreatePostInput) {
			in.ImageKey = strings.Replace(postTestKey, postTestUserID, postTestOtherID, 1)
		},
		"malformed key":          func(in *CreatePostInput) { in.ImageKey = "posts/../secret.jpg" },
		"caption too long":       func(in *CreatePostInput) { in.Caption = strings.Repeat("空", 501) },
		"missing captured_at":    func(in *CreatePostInput) { in.CapturedAt = time.Time{} },
		"captured in the future": func(in *CreatePostInput) { in.CapturedAt = now.Add(time.Hour) },
		"captured too long ago":  func(in *CreatePostInput) { in.CapturedAt = now.Add(-25 * time.Hour) },
		"latitude only":          func(in *CreatePostInput) { in.Longitude = nil },
		"latitude out of range":  func(in *CreatePostInput) { in.Latitude = ptr(91) },
		"longitude out of range": func(in *CreatePostInput) { in.Longitude = ptr(-181) },
	}
	for name, mutate := range invalid {
		t.Run(name, func(t *testing.T) {
			svc, repo, _ := newTestPostService()
			svc.now = func() time.Time { return now }
			in := valid()
			mutate(&in)
			if _, err := svc.CreatePost(context.Background(), postTestUserID, in); !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected invalid input, got %v", err)
			}
			if repo.created != nil {
				t.Fatal("post must not be created")
			}
		})
	}

	t.Run("caption of 500 characters is allowed", func(t *testing.T) {
		svc, _, _ := newTestPostService()
		svc.now = func() time.Time { return now }
		in := valid()
		in.Caption = strings.Repeat("空", 500)
		if _, err := svc.CreatePost(context.Background(), postTestUserID, in); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("image not uploaded", func(t *testing.T) {
		svc, _, store := newTestPostService()
		svc.now = func() time.Time { return now }
		delete(store.objects, postTestKey)
		if _, err := svc.CreatePost(context.Background(), postTestUserID, valid()); !errors.Is(err, ErrImageNotUploaded) {
			t.Fatalf("expected not uploaded, got %v", err)
		}
	})

	t.Run("uploaded image too large", func(t *testing.T) {
		svc, _, store := newTestPostService()
		svc.now = func() time.Time { return now }
		store.objects[postTestKey] = MaxImageBytes + 1
		if _, err := svc.CreatePost(context.Background(), postTestUserID, valid()); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected invalid input, got %v", err)
		}
	})
}

func TestPostService_ListPostsPagination(t *testing.T) {
	svc, repo, _ := newTestPostService()
	base := time.Date(2026, 12, 15, 9, 0, 0, 123456000, time.UTC)
	for i := 0; i < 3; i++ {
		repo.listPosts = append(repo.listPosts, &model.Post{
			ID:        []string{"aaaaaaaa-0000-0000-0000-000000000001", "aaaaaaaa-0000-0000-0000-000000000002", "aaaaaaaa-0000-0000-0000-000000000003"}[i],
			ImageKey:  postTestKey,
			CreatedAt: base.Add(-time.Duration(i) * time.Minute),
		})
	}

	page, err := svc.ListPosts(context.Background(), "", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.listed.Limit != 3 {
		t.Fatalf("should fetch limit+1, got %d", repo.listed.Limit)
	}
	if len(page.Posts) != 2 || page.NextCursor == "" {
		t.Fatalf("unexpected page: %d posts, cursor %q", len(page.Posts), page.NextCursor)
	}

	cursor, err := decodePostCursor(page.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if cursor.ID != "aaaaaaaa-0000-0000-0000-000000000002" || !cursor.CreatedAt.Equal(base.Add(-time.Minute)) {
		t.Fatalf("unexpected cursor %+v", cursor)
	}

	if _, err := svc.ListPosts(context.Background(), "", page.NextCursor, 2); err != nil {
		t.Fatal(err)
	}
	if repo.listed.Before == nil || repo.listed.Before.ID != cursor.ID {
		t.Fatalf("cursor was not passed to repository: %+v", repo.listed.Before)
	}

	if _, err := svc.ListPosts(context.Background(), "", "not-a-cursor", 2); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid cursor, got %v", err)
	}
	if _, err := svc.ListPosts(context.Background(), "", "", 1000); err != nil || repo.listed.Limit != MaxPostsLimit+1 {
		t.Fatalf("limit should be capped, got %d (%v)", repo.listed.Limit, err)
	}
}

func TestPostService_DeletePost(t *testing.T) {
	postID := "33333333-3333-3333-3333-333333333333"

	t.Run("owner deletes post and image", func(t *testing.T) {
		svc, repo, store := newTestPostService()
		repo.deleteRes.key, repo.deleteRes.deleted = postTestKey, true
		if err := svc.DeletePost(context.Background(), postTestUserID, postID); err != nil {
			t.Fatal(err)
		}
		if len(store.deleted) != 1 || store.deleted[0] != postTestKey {
			t.Fatalf("image was not deleted: %v", store.deleted)
		}
	})

	t.Run("other user is forbidden", func(t *testing.T) {
		svc, _, store := newTestPostService()
		if err := svc.DeletePost(context.Background(), postTestOtherID, postID); !errors.Is(err, ErrForbidden) {
			t.Fatalf("expected forbidden, got %v", err)
		}
		if len(store.deleted) != 0 {
			t.Fatal("image must not be deleted")
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc, repo, _ := newTestPostService()
		repo.deleteRes.err = domain.ErrPostNotFound
		if err := svc.DeletePost(context.Background(), postTestUserID, postID); !errors.Is(err, ErrPostNotFound) {
			t.Fatalf("expected not found, got %v", err)
		}
	})
}

func TestListFeed_UsesFollowingFilter(t *testing.T) {
	svc, repo, _ := newTestPostService()

	if _, err := svc.ListFeed(context.Background(), postTestUserID, "", 5); err != nil {
		t.Fatal(err)
	}
	if repo.listed.FeedOf != postTestUserID || repo.listed.UserID != "" || repo.listed.Limit != 6 {
		t.Fatalf("unexpected filter: %+v", repo.listed)
	}

	if _, err := svc.ListFeed(context.Background(), "nope", "", 5); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

type fakeWeather struct {
	w   *weather.Weather
	err error
}

func (f fakeWeather) At(context.Context, float64, float64, time.Time) (*weather.Weather, error) {
	return f.w, f.err
}

func TestPostService_CreatePost_TimeSlotAndWeather(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	// 昼 11:00〜13:00、夜 22:30〜0:30（日本時間）。2026-12-15 東京の日の入りは 16:29
	schedule := sky.NewFixedSchedule(11*time.Hour, 22*time.Hour+30*time.Minute)
	at := func(h, m int) time.Time { return time.Date(2026, 12, 15, h, m, 0, 0, jst) }

	input := func(captured time.Time) CreatePostInput {
		return CreatePostInput{
			ImageKey:   postTestKey,
			CapturedAt: captured,
			Latitude:   ptr(35.6812),
			Longitude:  ptr(139.7671),
			TimeZone:   "Asia/Tokyo",
		}
	}
	newSvc := func(now time.Time, w weather.Client) (*PostService, *fakePostRepo) {
		repo := &fakePostRepo{}
		store := &fakeStorage{objects: map[string]int64{postTestKey: 1000}}
		opts := []PostServiceOption{WithTimeSlots(schedule)}
		if w != nil {
			opts = append(opts, WithWeather(w))
		}
		svc := NewPostService(repo, store, opts...)
		svc.now = func() time.Time { return now }
		return svc, repo
	}

	t.Run("sunset slot with weather", func(t *testing.T) {
		svc, repo := newSvc(at(16, 35), fakeWeather{w: &weather.Weather{Code: 1, TemperatureC: 9.2, CloudCover: 10}})
		if _, err := svc.CreatePost(context.Background(), postTestUserID, input(at(16, 30))); err != nil {
			t.Fatal(err)
		}
		p := repo.created
		if p.TimeSlot != "evening" || p.SlotDate != "2026-12-15" || p.TimeZone != "Asia/Tokyo" || p.SunsetAt == nil || p.SunriseAt == nil {
			t.Fatalf("unexpected slot: %+v", p)
		}
		if p.Weather == nil || p.Weather.Code != 1 || p.Weather.TemperatureC != 9.2 {
			t.Fatalf("unexpected weather: %+v", p.Weather)
		}
	})

	t.Run("weather failure does not block posting", func(t *testing.T) {
		svc, repo := newSvc(at(11, 30), fakeWeather{err: errors.New("down")})
		if _, err := svc.CreatePost(context.Background(), postTestUserID, input(at(11, 20))); err != nil {
			t.Fatal(err)
		}
		if repo.created.TimeSlot != "day" || repo.created.Weather != nil {
			t.Fatalf("unexpected post: %+v", repo.created)
		}
	})

	t.Run("no location: clock slots only, no weather", func(t *testing.T) {
		svc, repo := newSvc(at(23, 0), fakeWeather{w: &weather.Weather{}})
		in := input(at(22, 45))
		in.Latitude, in.Longitude = nil, nil
		if _, err := svc.CreatePost(context.Background(), postTestUserID, in); err != nil {
			t.Fatal(err)
		}
		if repo.created.TimeSlot != "night" || repo.created.SunriseAt != nil || repo.created.Weather != nil {
			t.Fatalf("unexpected post: %+v", repo.created)
		}
	})

	t.Run("outside of every slot", func(t *testing.T) {
		svc, repo := newSvc(at(14, 0), nil)
		if _, err := svc.CreatePost(context.Background(), postTestUserID, input(at(14, 0))); !errors.Is(err, ErrOutsideTimeSlot) {
			t.Fatalf("expected ErrOutsideTimeSlot, got %v", err)
		}
		if repo.created != nil {
			t.Fatal("post must not be created")
		}
	})

	t.Run("posting long after the slot ended", func(t *testing.T) {
		// 11:30 に撮った写真を 14:00 に投稿（枠は13:00まで＋猶予30分）
		svc, _ := newSvc(at(14, 0), nil)
		if _, err := svc.CreatePost(context.Background(), postTestUserID, input(at(11, 30))); !errors.Is(err, ErrOutsideTimeSlot) {
			t.Fatalf("expected ErrOutsideTimeSlot, got %v", err)
		}
	})

	t.Run("invalid time zone", func(t *testing.T) {
		svc, _ := newSvc(at(11, 30), nil)
		in := input(at(11, 20))
		in.TimeZone = "Local"
		if _, err := svc.CreatePost(context.Background(), postTestUserID, in); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected invalid input, got %v", err)
		}
	})
}

func TestPostService_CurrentTimeSlot(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	svc := NewPostService(&fakePostRepo{}, &fakeStorage{}, WithTimeSlots(sky.NewFixedSchedule(11*time.Hour, 22*time.Hour)))
	svc.now = func() time.Time { return time.Date(2026, 12, 15, 9, 0, 0, 0, jst) }

	status, err := svc.CurrentTimeSlot(context.Background(), ptr(35.6812), ptr(139.7671), "Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	if status.Current != nil || status.Next == nil || status.Next.Slot != sky.SlotDay || status.NextStartKnown {
		t.Fatalf("random slot time must be hidden until it starts: %+v", status)
	}

	svc.now = func() time.Time { return time.Date(2026, 12, 15, 14, 0, 0, 0, jst) }
	status, err = svc.CurrentTimeSlot(context.Background(), ptr(35.6812), ptr(139.7671), "Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	if status.Next == nil || status.Next.Slot != sky.SlotEvening || !status.NextStartKnown {
		t.Fatalf("sunset time should be shown: %+v", status)
	}

	if _, err := svc.CurrentTimeSlot(context.Background(), ptr(35), nil, ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}
