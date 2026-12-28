package model

import "time"

// Post は空の写真の投稿
type Post struct {
	ID         string
	UserID     string
	ImageKey   string // ストレージ（R2 / ローカル）上のオブジェクトキー
	Caption    string
	CapturedAt time.Time
	Latitude   *float64
	Longitude  *float64
	CreatedAt  time.Time
	UpdatedAt  time.Time

	// 時間帯（PR以前の投稿は空）
	TimeSlot string // morning / day / evening / night
	SlotDate string // 時間帯が属する現地の日付 YYYY-MM-DD
	TimeZone string // 撮影地のタイムゾーン（IANA名）
	// 撮影地のその日の日の出・日の入り（位置情報なし・白夜/極夜なら nil）
	SunriseAt *time.Time
	SunsetAt  *time.Time
	// 撮影時の天気（取得できなかったら nil）
	Weather *PostWeather
	// 写真から取り出した空の色（#RRGGBB。取り出せなかったら空）
	SkyColor string

	// ほかの人に見せる位置の設定と、地図に出す位置（private なら nil）
	LocationSharing string // private / approximate / exact
	MapLatitude     *float64
	MapLongitude    *float64

	// 投稿者（一覧・取得時にJOINして埋める）
	Author PostAuthor
}

// 位置をほかの人にどこまで見せるか
const (
	LocationPrivate     = "private"     // 地図に出さない
	LocationApproximate = "approximate" // 半径1km以内でずらして出す
	LocationExact       = "exact"       // 撮影した位置をそのまま出す
)

type PostAuthor struct {
	ID          string
	Username    string
	DisplayName string
	AvatarKey   string
}

// HasLocation は位置情報が付いているか
func (p *Post) HasLocation() bool {
	return p.Latitude != nil && p.Longitude != nil
}

// 空のリアクションの種類
var ReactionKinds = []string{"beautiful", "same_sky", "healing", "want_to_go"}

// ReactionSummary は1つの投稿に付いた、ある種類のリアクションの数
type ReactionSummary struct {
	Kind    string
	Count   int
	Reacted bool // 見ている人が付けているか
}

// PostWeather は撮影地・撮影時刻の天気
type PostWeather struct {
	Code         int     // WMO天気コード
	TemperatureC float64 // 気温（℃）
	CloudCover   int     // 雲量（%）
}
