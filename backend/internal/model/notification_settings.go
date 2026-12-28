package model

// NotificationSettings はユーザーごとの通知の設定
type NotificationSettings struct {
	// 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻）
	TimeSlots bool
	// おすそわけ通知（相互フォローの人の投稿）
	Osusowake bool
	// 1年前の空のお知らせ
	Memories bool
	// 23時〜7時はおすそわけを送らない
	QuietHours bool
}

// DefaultNotificationSettings は設定を保存していないユーザーの値（すべてON）
func DefaultNotificationSettings() NotificationSettings {
	return NotificationSettings{TimeSlots: true, Osusowake: true, Memories: true, QuietHours: true}
}
