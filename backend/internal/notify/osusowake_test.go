package notify

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"skyshare/internal/model"
	"skyshare/internal/sky"
)

type fakeOsusowakeStore struct {
	devices []*model.OsusowakeCandidate
	err     error
	deleted []string
}

func (f *fakeOsusowakeStore) ListOsusowakeCandidates(context.Context, string) ([]*model.OsusowakeCandidate, error) {
	return f.devices, f.err
}
func (f *fakeOsusowakeStore) DeleteTokens(_ context.Context, tokens []string) error {
	f.deleted = append(f.deleted, tokens...)
	return nil
}

func TestOsusowake_Notify(t *testing.T) {
	store := &fakeOsusowakeStore{devices: []*model.OsusowakeCandidate{candidate("u2", "a", false), candidate("u3", "b", false)}}
	sender := &fakeSender{invalid: []string{"b"}}
	post := &model.Post{ID: "p1", UserID: "u1", TimeSlot: "evening", Author: model.PostAuthor{DisplayName: "そら"}}

	if err := NewOsusowake(store, sender).Notify(context.Background(), post); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 || sender.sent[0].Body != "そらさんが夕方の空を投稿しました" || sender.sent[0].Data["url"] != "/users/u1" {
		t.Fatalf("unexpected messages: %+v", sender.sent)
	}
	if len(store.deleted) != 1 || store.deleted[0] != "b" {
		t.Fatalf("invalid tokens should be removed: %v", store.deleted)
	}
}

func TestOsusowake_NoRecipientsOrError(t *testing.T) {
	sender := &fakeSender{}
	if err := NewOsusowake(&fakeOsusowakeStore{}, sender).Notify(context.Background(), &model.Post{}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("db")
	if err := NewOsusowake(&fakeOsusowakeStore{err: want}, sender).Notify(context.Background(), &model.Post{}); !errors.Is(err, want) {
		t.Fatalf("got %v", err)
	}
	if len(sender.sent) != 0 {
		t.Fatalf("nothing should be sent: %+v", sender.sent)
	}
}

func candidate(userID, token string, quiet bool) *model.OsusowakeCandidate {
	return &model.OsusowakeCandidate{
		PushDevice: model.PushDevice{UserID: userID, Token: token, TimeZone: "Asia/Tokyo"},
		QuietHours: quiet,
	}
}

// 人数の上限までランダムに選び、選ばれた人にはすべての端末へ送る
func TestPickRecipients_Random(t *testing.T) {
	var all []*model.OsusowakeCandidate
	for _, id := range []string{"a", "b", "c", "d", "e"} {
		all = append(all, candidate(id, id+"1", true), candidate(id, id+"2", true))
	}
	seen := map[string]bool{}
	for range 200 {
		picked := pickRecipients(all, at(12, 0), 3)
		users := map[string]int{}
		for _, p := range picked {
			users[p.UserID]++
			seen[p.UserID] = true
		}
		if len(users) != 3 || len(picked) != 6 {
			t.Fatalf("want 3 users with 2 devices each, got %v", users)
		}
	}
	if len(seen) != 5 {
		t.Fatalf("recipients should be random: %v", seen)
	}
}

// 23時〜7時（現地時刻）は、控える設定の人を選ばない
func TestPickRecipients_QuietHours(t *testing.T) {
	newYork := candidate("ny", "ny", true)
	newYork.TimeZone = "America/New_York"
	all := []*model.OsusowakeCandidate{candidate("quiet", "q", true), candidate("always", "a", false), newYork}
	for _, tt := range []struct {
		hour, minute int
		want         []string
	}{
		{22, 59, []string{"always", "ny", "quiet"}}, // ニューヨークは 8:59
		{23, 0, []string{"always", "ny"}},
		{3, 0, []string{"always", "ny"}},
		{6, 59, []string{"always", "ny"}},
		{7, 0, []string{"always", "ny", "quiet"}},
		{14, 0, []string{"always", "quiet"}}, // ニューヨークは 0:00
	} {
		var got []string
		for _, p := range pickRecipients(all, at(tt.hour, tt.minute), 3) {
			got = append(got, p.UserID)
		}
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%02d:%02d: got %v, want %v", tt.hour, tt.minute, got, tt.want)
		}
	}
}

func TestNotifier_Memories(t *testing.T) {
	device := func(user, token, tz string, dates ...string) *model.MemoryDevice {
		return &model.MemoryDevice{PushDevice: model.PushDevice{UserID: user, Token: token, TimeZone: tz}, Dates: dates}
	}
	store := &fakeStore{memories: []*model.MemoryDevice{
		device("u1", "a", "Asia/Tokyo", "2025-12-15"),
		device("u1", "b", "Asia/Tokyo", "2025-12-15"),
		device("u2", "c", "Asia/Tokyo", "2025-12-14"), // 別の日
		device("u3", "d", "America/New_York", "2025-12-15"),
	}}
	sender := &fakeSender{}
	n := NewNotifier(store, sender, sky.NewFixedSchedule(11*time.Hour, 22*time.Hour))
	tick := func(from, to time.Time) int {
		t.Helper()
		sender.sent = nil
		if err := n.Tick(context.Background(), from, to); err != nil {
			t.Fatal(err)
		}
		return len(sender.sent)
	}
	if got := tick(at(7, 58), at(7, 59)); got != 0 {
		t.Fatalf("too early: %d", got)
	}
	if got := tick(at(7, 59), at(8, 0)); got != 2 {
		t.Fatalf("both devices of u1 should get it: %d", got)
	}
	if m := sender.sent[0]; m.Data["url"] != "/users/u1/calendar?date=2025-12-15" {
		t.Fatalf("unexpected message: %+v", m)
	}
	if got := tick(at(7, 59), at(8, 0)); got != 0 {
		t.Fatalf("must not send twice: %d", got)
	}
	// ニューヨークの8時（日本の22時）
	if got := tick(at(21, 59).Add(30*time.Second), at(22, 0)); got != 1 || sender.sent[0].To != "d" {
		t.Fatalf("unexpected: %+v", sender.sent)
	}
}
