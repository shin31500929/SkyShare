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

	// 投稿者（一覧・取得時にJOINして埋める）
	Author PostAuthor
}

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
