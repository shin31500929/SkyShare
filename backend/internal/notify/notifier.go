package notify

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"skyshare/internal/model"
	"skyshare/internal/sky"
)

const (
	// DefaultInterval は時間帯の始まりを確認する間隔
	DefaultInterval = time.Minute
	// maxDelay を過ぎた通知は送らない（サーバーが止まっていた後にまとめて届かないように）
	maxDelay = 10 * time.Minute
	// 送信記録を残す期間
	deliveryRetention = 7 * 24 * time.Hour
)

// DeviceStore は通知先の端末と送信記録
type DeviceStore interface {
	ListNotifiable(ctx context.Context) ([]*model.PushDevice, error)
	// ListMemoryDevices は、1年前の空を知らせる端末のうち from〜to に投稿した人のものを返す
	ListMemoryDevices(ctx context.Context, from, to string) ([]*model.MemoryDevice, error)
	MarkDelivered(ctx context.Context, userID, slot, slotDate string) (bool, error)
	DeleteTokens(ctx context.Context, tokens []string) error
	DeleteDeliveriesBefore(ctx context.Context, before time.Time) error
}

// Notifier は時間帯が始まったユーザーにプッシュ通知を送る
type Notifier struct {
	store    DeviceStore
	sender   Sender
	schedule *sky.Schedule
	now      func() time.Time
	interval time.Duration
}

func NewNotifier(store DeviceStore, sender Sender, schedule *sky.Schedule) *Notifier {
	return &Notifier{store: store, sender: sender, schedule: schedule, now: time.Now, interval: DefaultInterval}
}

// Run は ctx が終わるまで、1分ごとに時間帯の始まりを確認して通知する
func (n *Notifier) Run(ctx context.Context) {
	ticker := time.NewTicker(n.interval)
	defer ticker.Stop()

	from := n.now().Add(-n.interval)
	lastCleanup := time.Time{}
	for {
		to := n.now()
		if err := n.Tick(ctx, from, to); err != nil {
			log.Printf("push notifications: %v", err)
		}
		from = to

		if to.Sub(lastCleanup) > time.Hour {
			if err := n.store.DeleteDeliveriesBefore(ctx, to.Add(-deliveryRetention)); err != nil {
				log.Printf("push notifications: %v", err)
			}
			lastCleanup = to
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Tick は (from, to] に始まった時間帯と、1年前の空を通知する
func (n *Notifier) Tick(ctx context.Context, from, to time.Time) error {
	// 片方の準備に失敗しても、もう片方は送る
	messages, slotErr := n.slotMessages(ctx, from, to)
	memories, memoryErr := n.memoryMessages(ctx, from, to)
	return errors.Join(slotErr, memoryErr, n.send(ctx, append(messages, memories...)))
}

// slotMessages は (from, to] に始まった時間帯の通知を作る
func (n *Notifier) slotMessages(ctx context.Context, from, to time.Time) ([]Message, error) {
	devices, err := n.store.ListNotifiable(ctx)
	if err != nil {
		return nil, err
	}

	// ユーザーごとにまとめる（先頭が最後に更新された端末）
	byUser := map[string][]*model.PushDevice{}
	var order []string
	for _, d := range devices {
		if _, ok := byUser[d.UserID]; !ok {
			order = append(order, d.UserID)
		}
		byUser[d.UserID] = append(byUser[d.UserID], d)
	}

	var messages []Message
	for _, userID := range order {
		userDevices := byUser[userID]
		// 時刻と位置は、いちばん最近アプリを開いた端末のものを使う
		primary := userDevices[0]
		tz, err := time.LoadLocation(primary.TimeZone)
		if err != nil {
			continue
		}
		var loc *sky.Location
		if primary.Latitude != nil && primary.Longitude != nil {
			loc = &sky.Location{Latitude: *primary.Latitude, Longitude: *primary.Longitude}
		}

		for _, w := range sky.WindowsAround(to, loc, tz, n.schedule) {
			if !w.Start.After(from) || w.Start.After(to) || to.Sub(w.Start) > maxDelay {
				continue
			}
			first, err := n.store.MarkDelivered(ctx, userID, string(w.Slot), w.Date)
			if err != nil {
				return messages, err
			}
			if !first {
				continue // 別のサーバーがもう送った
			}
			for _, d := range userDevices {
				messages = append(messages, buildMessage(d.Token, w, tz))
			}
		}
	}

	return messages, nil
}

func (n *Notifier) send(ctx context.Context, messages []Message) error {
	if len(messages) == 0 {
		return nil
	}
	res, sendErr := n.sender.Send(ctx, messages)
	if res != nil {
		if len(res.InvalidTokens) > 0 {
			if err := n.store.DeleteTokens(ctx, res.InvalidTokens); err != nil {
				log.Printf("push notifications: %v", err)
			}
		}
		log.Printf("push notifications: sent %d, failed %d", res.Sent, res.Failed)
	}
	return sendErr
}

func buildMessage(token string, w sky.Window, tz *time.Location) Message {
	var title, body string
	switch w.Slot {
	case sky.SlotMorning:
		sunrise := w.Start.Add(sky.SunWindowHalfWidth).In(tz)
		title = "🌅 まもなく日の出です"
		body = fmt.Sprintf("日の出は %s。前後15分が早朝の空を投稿できる時間です", sunrise.Format("15:04"))
	case sky.SlotEvening:
		sunset := w.Start.Add(sky.SunWindowHalfWidth).In(tz)
		title = "🌇 まもなく日の入りです"
		body = fmt.Sprintf("日の入りは %s。前後15分が夕方の空を投稿できる時間です", sunset.Format("15:04"))
	case sky.SlotDay:
		title = "☀️ 昼の空を撮ろう"
		body = fmt.Sprintf("今から2時間（%sまで）、昼の空を投稿できます", w.End.In(tz).Format("15:04"))
	default:
		title = "🌙 夜の空を撮ろう"
		body = fmt.Sprintf("今から2時間（%sまで）、夜の空を投稿できます", w.End.In(tz).Format("15:04"))
	}
	return Message{
		To:        token,
		Title:     title,
		Body:      body,
		Sound:     "default",
		Priority:  "high",
		ChannelID: "time-slots",
		TTL:       int(w.End.Sub(w.Start).Seconds()),
		Data: map[string]any{
			"type":      "time_slot",
			"slot":      string(w.Slot),
			"slot_date": w.Date,
			"url":       "/post/new",
		},
	}
}
