package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"skyshare/internal/model"
	"skyshare/internal/sky"
)

type fakeStore struct {
	mu        sync.Mutex
	devices   []*model.PushDevice
	delivered map[string]bool
	deleted   []string
	memories  []*model.MemoryDevice
}

func (f *fakeStore) ListNotifiable(context.Context) ([]*model.PushDevice, error) {
	return f.devices, nil
}
func (f *fakeStore) ListMemoryDevices(context.Context, string, string) ([]*model.MemoryDevice, error) {
	return f.memories, nil
}
func (f *fakeStore) MarkDelivered(_ context.Context, userID, slot, date string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.delivered == nil {
		f.delivered = map[string]bool{}
	}
	key := userID + "|" + slot + "|" + date
	if f.delivered[key] {
		return false, nil
	}
	f.delivered[key] = true
	return true, nil
}
func (f *fakeStore) DeleteTokens(_ context.Context, tokens []string) error {
	f.deleted = append(f.deleted, tokens...)
	return nil
}
func (f *fakeStore) DeleteDeliveriesBefore(context.Context, time.Time) error { return nil }

type fakeSender struct {
	sent    []Message
	invalid []string
}

func (f *fakeSender) Send(_ context.Context, m []Message) (*Result, error) {
	f.sent = append(f.sent, m...)
	return &Result{Sent: len(m), InvalidTokens: f.invalid}, nil
}

var jst = time.FixedZone("JST", 9*60*60)

func at(h, m int) time.Time { return time.Date(2026, 12, 15, h, m, 0, 0, jst) }

func ptr(v float64) *float64 { return &v }

func TestNotifier_Tick(t *testing.T) {
	// 昼 11:00、夜 22:30（日本時間）。東京 2026-12-15 の日の出 6:43 / 日の入り 16:29
	schedule := sky.NewFixedSchedule(11*time.Hour, 22*time.Hour+30*time.Minute)
	store := &fakeStore{devices: []*model.PushDevice{
		{UserID: "u1", Token: "ExponentPushToken[a]", TimeZone: "Asia/Tokyo", Latitude: ptr(35.68), Longitude: ptr(139.77)},
		{UserID: "u1", Token: "ExponentPushToken[b]", TimeZone: "Asia/Tokyo"},
		{UserID: "u2", Token: "ExponentPushToken[c]", TimeZone: "Asia/Tokyo"}, // 位置なし
		{UserID: "u3", Token: "ExponentPushToken[d]", TimeZone: "Bad/Zone"},
	}}
	sender := &fakeSender{}
	n := NewNotifier(store, sender, schedule)

	// 10:59〜11:00：昼が始まる → u1 の2台と u2 に送る
	if err := n.Tick(context.Background(), at(10, 59), at(11, 0)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 3 {
		t.Fatalf("expected 3 messages, got %d: %+v", len(sender.sent), sender.sent)
	}
	m := sender.sent[0]
	if m.Data["slot"] != "day" || m.Data["url"] != "/post/new" || !strings.Contains(m.Body, "13:00") {
		t.Fatalf("unexpected message: %+v", m)
	}

	// 同じ区間をもう一度（別のサーバー・再実行）→ 送らない
	sender.sent = nil
	if err := n.Tick(context.Background(), at(10, 59), at(11, 0)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 0 {
		t.Fatalf("must not send twice: %+v", sender.sent)
	}

	// 日の入りの15分前（16:14頃）：位置のある u1 だけ
	sender.sent = nil
	if err := n.Tick(context.Background(), at(16, 10), at(16, 15)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 2 || sender.sent[0].Data["slot"] != "evening" || !strings.Contains(sender.sent[0].Body, "日の入りは 16:2") {
		t.Fatalf("unexpected evening messages: %+v", sender.sent)
	}

	// 何も始まらない区間
	sender.sent = nil
	if err := n.Tick(context.Background(), at(14, 0), at(14, 1)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 0 {
		t.Fatalf("nothing should be sent: %+v", sender.sent)
	}
}

func TestNotifier_SkipsStaleAndRemovesInvalidTokens(t *testing.T) {
	schedule := sky.NewFixedSchedule(11*time.Hour, 22*time.Hour)
	store := &fakeStore{devices: []*model.PushDevice{{UserID: "u1", Token: "ExponentPushToken[a]", TimeZone: "Asia/Tokyo"}}}
	sender := &fakeSender{invalid: []string{"ExponentPushToken[a]"}}
	n := NewNotifier(store, sender, schedule)

	// サーバーが止まっていて、昼の開始から30分たってから確認した → 送らない
	if err := n.Tick(context.Background(), at(10, 0), at(11, 30)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 0 {
		t.Fatalf("stale notification must not be sent: %+v", sender.sent)
	}

	if err := n.Tick(context.Background(), at(21, 59), at(22, 0)); err != nil {
		t.Fatal(err)
	}
	if len(sender.sent) != 1 || sender.sent[0].Data["slot"] != "night" {
		t.Fatalf("unexpected: %+v", sender.sent)
	}
	if len(store.deleted) != 1 || store.deleted[0] != "ExponentPushToken[a]" {
		t.Fatalf("invalid token should be deleted: %v", store.deleted)
	}
}

func TestExpoClient_Send(t *testing.T) {
	var batches [][]Message
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		var batch []Message
		if err := json.Unmarshal(body, &batch); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		batches = append(batches, batch)
		tickets := make([]map[string]any, len(batch))
		for i, m := range batch {
			if m.To == "ExponentPushToken[gone]" {
				tickets[i] = map[string]any{"status": "error", "message": "not registered", "details": map[string]any{"error": "DeviceNotRegistered"}}
			} else {
				tickets[i] = map[string]any{"status": "ok", "id": "r"}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": tickets})
	}))
	defer srv.Close()

	messages := make([]Message, 150)
	for i := range messages {
		messages[i] = Message{To: "ExponentPushToken[ok]", Title: "t"}
	}
	messages[120].To = "ExponentPushToken[gone]"

	res, err := NewExpoClient(srv.URL, "secret", srv.Client()).Send(context.Background(), messages)
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 2 || len(batches[0]) != 100 || len(batches[1]) != 50 {
		t.Fatalf("should send in batches of 100: %d", len(batches))
	}
	if res.Sent != 149 || res.Failed != 1 || len(res.InvalidTokens) != 1 || res.InvalidTokens[0] != "ExponentPushToken[gone]" {
		t.Fatalf("unexpected result: %+v", res)
	}
	if auth != "Bearer secret" {
		t.Fatalf("access token should be sent: %q", auth)
	}
}

func TestExpoClient_RequestError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"errors":[{"code":"TOO_MANY_REQUESTS","message":"slow down"}]}`))
	}))
	defer srv.Close()

	res, err := NewExpoClient(srv.URL, "", srv.Client()).Send(context.Background(), []Message{{To: "ExponentPushToken[a]"}})
	if err == nil || !strings.Contains(err.Error(), "TOO_MANY_REQUESTS") || res.Failed != 1 {
		t.Fatalf("expected error, got %v %+v", err, res)
	}
}
