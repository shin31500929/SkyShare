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
	// 位置をほかの人にどこまで見せるか（private / approximate / exact）。省略すると private
	LocationSharing string `json:"location_sharing"`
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

// MapLocationResponse は地図に出す位置
type MapLocationResponse struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	// true なら半径1km以内でずらした位置
	Approximate bool `json:"approximate"`
}

type PostResponse struct {
	ID         string             `json:"id"`
	ImageURL   string             `json:"image_url"`
	Caption    string             `json:"caption"`
	CapturedAt time.Time          `json:"captured_at"`
	CreatedAt  time.Time          `json:"created_at"`
	Author     PostAuthorResponse `json:"author"`
	IsMine     bool               `json:"is_mine"`
	// 正確な位置は本人にだけ返す
	Location *LocationResponse `json:"location"`
	// 地図に出す位置（投稿者が地図に出さない設定なら null）
	MapLocation *MapLocationResponse `json:"map_location"`
	// 時間帯（morning / day / evening / night）。この機能より前の投稿は null
	TimeSlot *string `json:"time_slot"`
	SlotDate *string `json:"slot_date"`
	// 撮影地のタイムゾーン（IANA名）。日の出・日の入りなどを撮影地の時刻で表示するのに使う
	TimeZone *string `json:"time_zone"`
	// 撮影地のその日の日の出・日の入り（本人以外には分単位。秒まで返すと撮影地を割り出せるため）
	SunriseAt *time.Time `json:"sunrise_at"`
	SunsetAt  *time.Time `json:"sunset_at"`
	// 撮影時の天気（取得できなかったら null）
	Weather *WeatherResponse `json:"weather"`
	// 写真から取り出した空の色（#RRGGBB。取り出せなかったら null）
	SkyColor *string `json:"sky_color"`
	// 付いているリアクションだけ（0件の種類は含めない）
	Reactions []ReactionResponse `json:"reactions"`
}

type ReactionResponse struct {
	// beautiful（きれい）/ same_sky（同じ空！）/ healing（癒された）/ want_to_go（行ってみたい）
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	// 自分が付けているか
	Reacted bool `json:"reacted"`
}

// PUT / DELETE /posts/:id/reactions/:kind
type ReactionsResponse struct {
	Reactions []ReactionResponse `json:"reactions"`
}

// GET /users/:id/sky-days
type SkyDaysResponse struct {
	Days []SkyDayResponse `json:"days"`
}

type SkyDayResponse struct {
	Date  string            `json:"date"`
	Slots []SkySlotResponse `json:"slots"`
}

type SkySlotResponse struct {
	Slot     string  `json:"slot"`
	PostID   string  `json:"post_id"`
	ImageURL string  `json:"image_url"`
	Color    *string `json:"color"`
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

// GET /map/posts
type MapPostsResponse struct {
	Posts []PostResponse `json:"posts"`
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	NextCursor *string        `json:"next_cursor"`
}
