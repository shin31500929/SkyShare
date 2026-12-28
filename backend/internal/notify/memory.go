package notify

import (
	"context"
	"slices"
	"time"

	"skyshare/internal/model"
)

const (
	// 1年前の空を知らせる時刻（現地時刻）
	memoryHour = 8
	memoryTTL  = 12 * time.Hour
	// 送信記録に残す名前（時間帯の通知と同じ表を使う）
	memoryDelivery = "memory"
)

// memoryMessages は (from, to] に現地の8時を迎えた人のうち、1年前の同じ日に空を投稿した人への通知を作る
func (n *Notifier) memoryMessages(ctx context.Context, from, to time.Time) ([]Message, error) {
	// タイムゾーンで日付が前後にずれる分も含めて探す
	lastYear := to.UTC().AddDate(-1, 0, 0)
	devices, err := n.store.ListMemoryDevices(ctx,
		lastYear.AddDate(0, 0, -2).Format(time.DateOnly), lastYear.AddDate(0, 0, 2).Format(time.DateOnly))
	if err != nil {
		return nil, err
	}

	byUser := map[string][]*model.MemoryDevice{}
	var order []string
	for _, d := range devices {
		if _, ok := byUser[d.UserID]; !ok {
			order = append(order, d.UserID)
		}
		byUser[d.UserID] = append(byUser[d.UserID], d)
	}

	var messages []Message
	for _, userID := range order {
		primary := byUser[userID][0] // いちばん最近アプリを開いた端末の時刻に合わせる
		tz, err := time.LoadLocation(primary.TimeZone)
		if err != nil {
			continue
		}
		local := to.In(tz)
		start := time.Date(local.Year(), local.Month(), local.Day(), memoryHour, 0, 0, 0, tz)
		if !start.After(from) || start.After(to) || to.Sub(start) > maxDelay {
			continue
		}
		date := local.AddDate(-1, 0, 0).Format(time.DateOnly)
		if !slices.Contains(primary.Dates, date) {
			continue
		}
		first, err := n.store.MarkDelivered(ctx, userID, memoryDelivery, local.Format(time.DateOnly))
		if err != nil {
			return messages, err
		}
		if !first {
			continue
		}
		for _, d := range byUser[userID] {
			messages = append(messages, Message{
				To:        d.Token,
				Title:     "🗓️ 1年前の空",
				Body:      "去年の今日に撮った空を見てみませんか？",
				Sound:     "default",
				ChannelID: "memories",
				TTL:       int(memoryTTL.Seconds()),
				Data: map[string]any{
					"type": "memory",
					"url":  "/users/" + userID + "/calendar?date=" + date,
				},
			})
		}
	}
	return messages, nil
}
