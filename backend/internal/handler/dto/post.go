package dto

import "time"

type CreateUploadURLRequest struct {
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

type UploadURLResponse struct {
	ObjectKey string            `json:"object_key"`
	UploadURL string            `json:"upload_url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type CreatePostRequest struct {
	ImageKey   string    `json:"image_key"`
	Caption    string    `json:"caption"`
	CapturedAt time.Time `json:"captured_at"`
	Latitude   *float64  `json:"latitude"`
	Longitude  *float64  `json:"longitude"`
	// 端末のタイムゾーン（IANA名 例: Asia/Tokyo）。省略すると日本時間
	TimeZone string `json:"time_zone"`
}

type PostAuthorResponse struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	AvatarKey   string `json:"avatar_key"`
}

type LocationResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type PostResponse struct {
	ID         string             `json:"id"`
	ImageURL   string             `json:"image_url"`
	Caption    string             `json:"caption"`
	CapturedAt time.Time          `json:"captured_at"`
	CreatedAt  time.Time          `json:"created_at"`
	Author     PostAuthorResponse `json:"author"`
	IsMine     bool               `json:"is_mine"`
	// 正確な位置は本人にだけ返す（他人に見せる位置はぼかしてから別途対応）
	Location *LocationResponse `json:"location"`
	// 時間帯（morning / day / evening / night）。この機能より前の投稿は null
	TimeSlot *string `json:"time_slot"`
	SlotDate *string `json:"slot_date"`
	// 撮影地のタイムゾーン（IANA名）。日の出・日の入りなどを撮影地の時刻で表示するのに使う
	TimeZone *string `json:"time_zone"`
	// 撮影地のその日の日の出・日の入り
	SunriseAt *time.Time `json:"sunrise_at"`
	SunsetAt  *time.Time `json:"sunset_at"`
	// 撮影時の天気（取得できなかったら null）
	Weather *WeatherResponse `json:"weather"`
}

type WeatherResponse struct {
	// WMO天気コード（0:快晴 1:晴れ 2:一部曇り 3:曇り 45,48:霧 51-57:霧雨 61-67:雨 71-77:雪 80-82:にわか雨 85,86:にわか雪 95-99:雷雨）
	Code         int     `json:"code"`
	TemperatureC float64 `json:"temperature_c"`
	CloudCover   int     `json:"cloud_cover"`
}

// TimeSlotWindowResponse は時間帯1つ分。昼・夜（ランダムな時刻）は始まるまで starts_at / ends_at が null
type TimeSlotWindowResponse struct {
	Slot     string     `json:"slot"`
	Date     string     `json:"date"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}

// GET /time-slots/current
type TimeSlotStatusResponse struct {
	Current   *TimeSlotWindowResponse `json:"current"`
	Next      *TimeSlotWindowResponse `json:"next"`
	SunriseAt *time.Time              `json:"sunrise_at"`
	SunsetAt  *time.Time              `json:"sunset_at"`
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	NextCursor *string        `json:"next_cursor"`
}
