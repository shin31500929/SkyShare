package notify

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"skyshare/internal/model"
	"skyshare/internal/sky"
)

const (
	// OsusowakeRecipients は1つの投稿をおすそわけする人数の上限
	OsusowakeRecipients = 3
	osusowakeTimeout    = 30 * time.Second
	osusowakeTTL        = 2 * time.Hour
	// おすそわけを控える時間（現地時刻）
	quietFrom = 23
	quietTo   = 7
)

// OsusowakeStore はおすそわけの相手を選ぶ
type OsusowakeStore interface {
	// ListOsusowakeCandidates は、投稿者と相互フォローでお知らせを受け取る人の端末を返す
	ListOsusowakeCandidates(ctx context.Context, postID string) ([]*model.OsusowakeCandidate, error)
	DeleteTokens(ctx context.Context, tokens []string) error
}

// Osusowake は、投稿があったことを相互フォローの人にランダムで知らせる
type Osusowake struct {
	store  OsusowakeStore
	sender Sender
	now    func() time.Time
}

func NewOsusowake(store OsusowakeStore, sender Sender) *Osusowake {
	return &Osusowake{store: store, sender: sender, now: time.Now}
}

// PostCreated は裏で通知を送る（投稿の応答を待たせず、失敗しても投稿は成功のまま）
func (o *Osusowake) PostCreated(post *model.Post) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), osusowakeTimeout)
		defer cancel()
		if err := o.Notify(ctx, post); err != nil {
			log.Printf("osusowake notifications: %v", err)
		}
	}()
}

// Notify は相手を選んで通知を送る
func (o *Osusowake) Notify(ctx context.Context, post *model.Post) error {
	candidates, err := o.store.ListOsusowakeCandidates(ctx, post.ID)
	if err != nil {
		return err
	}
	devices := pickRecipients(candidates, o.now(), OsusowakeRecipients)
	if len(devices) == 0 {
		return nil
	}

	messages := make([]Message, 0, len(devices))
	for _, d := range devices {
		messages = append(messages, osusowakeMessage(d.Token, post))
	}
	res, sendErr := o.sender.Send(ctx, messages)
	if res != nil {
		if err := o.store.DeleteTokens(ctx, res.InvalidTokens); err != nil {
			log.Printf("osusowake notifications: %v", err)
		}
		log.Printf("osusowake notifications: sent %d, failed %d", res.Sent, res.Failed)
	}
	return sendErr
}

// pickRecipients は、今受け取れる人の中から最大 limit 人をランダムに選び、その人たちの端末を返す
func pickRecipients(candidates []*model.OsusowakeCandidate, now time.Time, limit int) []*model.OsusowakeCandidate {
	byUser := map[string][]*model.OsusowakeCandidate{}
	var users []string
	for _, c := range candidates {
		if c.QuietHours && isQuietHour(now, c.TimeZone) {
			continue
		}
		if _, ok := byUser[c.UserID]; !ok {
			users = append(users, c.UserID)
		}
		byUser[c.UserID] = append(byUser[c.UserID], c)
	}
	rand.Shuffle(len(users), func(i, j int) { users[i], users[j] = users[j], users[i] })

	var picked []*model.OsusowakeCandidate
	for _, id := range users[:min(limit, len(users))] {
		picked = append(picked, byUser[id]...)
	}
	return picked
}

// isQuietHour は、その端末の現地時刻が 23時〜7時 か（タイムゾーンが分からなければ日本時間で判断する）
func isQuietHour(now time.Time, timeZone string) bool {
	tz, err := time.LoadLocation(timeZone)
	if err != nil {
		if tz, err = time.LoadLocation(sky.DefaultTimeZone); err != nil {
			return false
		}
	}
	hour := now.In(tz).Hour()
	return hour >= quietFrom || hour < quietTo
}

func osusowakeMessage(token string, post *model.Post) Message {
	name := post.Author.DisplayName
	if name == "" {
		name = post.Author.Username
	}
	icon, what := "☁️", "空"
	switch sky.Slot(post.TimeSlot) {
	case sky.SlotMorning:
		icon, what = "🌅", "早朝の空"
	case sky.SlotDay:
		icon, what = "☀️", "昼の空"
	case sky.SlotEvening:
		icon, what = "🌇", "夕方の空"
	case sky.SlotNight:
		icon, what = "🌙", "夜の空"
	}
	return Message{
		To:        token,
		Title:     icon + " 空のおすそわけ",
		Body:      fmt.Sprintf("%sさんが%sを投稿しました", name, what),
		Sound:     "default",
		ChannelID: "osusowake",
		TTL:       int(osusowakeTTL.Seconds()),
		Data: map[string]any{
			"type":    "osusowake",
			"post_id": post.ID,
			"url":     "/users/" + post.UserID,
		},
	}
}
