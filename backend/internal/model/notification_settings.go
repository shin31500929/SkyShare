package model

// NotificationSettings はユーザーごとの通知の設定
type NotificationSettings struct {
	// 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻）
	TimeSlots bool
}

// DefaultNotificationSettings は設定を保存していないユーザーの値（すべてON）
func DefaultNotificationSettings() NotificationSettings {
	return NotificationSettings{TimeSlots: true}
}
