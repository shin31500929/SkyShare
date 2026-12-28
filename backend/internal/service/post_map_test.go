package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"skyshare/internal/geo"
	"skyshare/internal/model"
	"skyshare/internal/repository"
)

type recordingNotifier struct{ posts []*model.Post }

func (r *recordingNotifier) PostCreated(p *model.Post) { r.posts = append(r.posts, p) }

func TestPostService_CreatePost_LocationSharing(t *testing.T) {
	const lat, lng = 35.6812, 139.7671
	tests := []struct {
		name, sharing string
		noLocation    bool
		want          string
		wantErr       bool
	}{
		{name: "default is private", want: model.LocationPrivate},
		{name: "private", sharing: "private", want: model.LocationPrivate},
		{name: "approximate", sharing: "approximate", want: model.LocationApproximate},
		{name: "exact", sharing: "exact", want: model.LocationExact},
		{name: "unknown", sharing: "everyone", wantErr: true},
		{name: "sharing without location", sharing: "approximate", noLocation: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _ := newTestPostService()
			notifier := &recordingNotifier{}
			WithBlurrer(geo.NewBlurrer([]byte("k")))(svc)
			WithPostNotifier(notifier)(svc)
			input := CreatePostInput{ImageKey: postTestKey, CapturedAt: time.Now(), LocationSharing: tt.sharing}
			if !tt.noLocation {
				input.Latitude, input.Longitude = ptr(lat), ptr(lng)
			}
			_, err := svc.CreatePost(context.Background(), postTestUserID, input)
			if tt.wantErr {
				if !errors.Is(err, ErrInvalidInput) || len(notifier.posts) != 0 {
					t.Fatalf("err = %v, notified %d", err, len(notifier.posts))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			p := repo.created
			if p.LocationSharing != tt.want || *p.Latitude != lat || len(notifier.posts) != 1 {
				t.Fatalf("unexpected post: %+v", p)
			}
			switch tt.want {
			case model.LocationPrivate:
				if p.MapLatitude != nil || p.MapLongitude != nil {
					t.Fatal("private post must not have a map location")
				}
			case model.LocationExact:
				if *p.MapLatitude != lat || *p.MapLongitude != lng {
					t.Fatal("exact post should keep its location")
				}
			case model.LocationApproximate:
				if *p.MapLatitude == lat && *p.MapLongitude == lng {
					t.Fatal("approximate post should be moved")
				}
			}
		})
	}
}

func TestPostService_ListMapPosts(t *testing.T) {
	svc, repo, _ := newTestPostService()
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	ok := repository.MapBounds{MinLat: 35, MaxLat: 36, MinLng: 170, MaxLng: -170} // 日付変更線をまたぐ
	if _, err := svc.ListMapPosts(context.Background(), ok); err != nil {
		t.Fatal(err)
	}
	if repo.mapBounds != ok || !repo.mapSince.Equal(now.Add(-7*24*time.Hour)) {
		t.Fatalf("unexpected query: %+v since %v", repo.mapBounds, repo.mapSince)
	}
	for _, bad := range []repository.MapBounds{
		{MinLat: 36, MaxLat: 35}, {MinLat: -91, MaxLat: 0}, {MinLat: 0, MaxLat: 1, MinLng: -181}, {MinLat: 0, MaxLat: 1, MaxLng: 181},
	} {
		if _, err := svc.ListMapPosts(context.Background(), bad); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("%+v: got %v", bad, err)
		}
	}
}
