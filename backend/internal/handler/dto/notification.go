package dto

// GET / PATCH /settings/notifications
type NotificationSettingsResponse struct {
	// 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻）
	TimeSlots bool `json:"time_slots"`
	// おすそわけ通知（相互フォローの人の投稿）
	Osusowake bool `json:"osusowake"`
	// 1年前の空のお知らせ
	Memories bool `json:"memories"`
	// 23時〜7時はおすそわけを送らない
	QuietHours bool `json:"quiet_hours"`
}

type UpdateNotificationSettingsRequest struct {
	TimeSlots  *bool `json:"time_slots"`
	Osusowake  *bool `json:"osusowake"`
	Memories   *bool `json:"memories"`
	QuietHours *bool `json:"quiet_hours"`
}
