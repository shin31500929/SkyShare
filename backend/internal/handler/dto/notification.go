package dto

// GET / PATCH /settings/notifications
type NotificationSettingsResponse struct {
	// 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻）
	TimeSlots bool `json:"time_slots"`
}

type UpdateNotificationSettingsRequest struct {
	TimeSlots *bool `json:"time_slots"`
}
