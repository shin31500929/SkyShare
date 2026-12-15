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
}

type PostListResponse struct {
	Posts      []PostResponse `json:"posts"`
	NextCursor *string        `json:"next_cursor"`
}
