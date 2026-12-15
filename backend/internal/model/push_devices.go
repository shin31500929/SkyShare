package model

// PushDevice はプッシュ通知を受け取る端末
type PushDevice struct {
	ID       string
	UserID   string
	Token    string // Expoのプッシュトークン（ExponentPushToken[...]）
	Platform string // ios / android
	TimeZone string // 端末のタイムゾーン（IANA名）
	// おおよその位置（日の出・日の入りの通知に使う。無ければ昼・夜の通知だけ）
	Latitude  *float64
	Longitude *float64
}
