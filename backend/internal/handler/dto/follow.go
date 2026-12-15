package dto

import "time"

// UserProfileResponse はプロフィール画面用のユーザー情報
type UserProfileResponse struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	DisplayName    string    `json:"display_name"`
	Bio            string    `json:"bio"`
	AvatarKey      string    `json:"avatar_key"`
	CreatedAt      time.Time `json:"created_at"`
	FollowerCount  int64     `json:"follower_count"`
	FollowingCount int64     `json:"following_count"`
	IsMe           bool      `json:"is_me"`
	IsFollowing    bool      `json:"is_following"`   // 自分がこのユーザーをフォローしている
	IsFollowedBy   bool      `json:"is_followed_by"` // このユーザーが自分をフォローしている
}

// FollowUserResponse はフォロー・フォロワー一覧の1件
type FollowUserResponse struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Bio         string    `json:"bio"`
	AvatarKey   string    `json:"avatar_key"`
	FollowedAt  time.Time `json:"followed_at"`
	IsMe        bool      `json:"is_me"`
	IsFollowing bool      `json:"is_following"`
}

type FollowListResponse struct {
	Users      []FollowUserResponse `json:"users"`
	NextCursor *string              `json:"next_cursor"`
}

// UserSearchResultResponse はユーザー検索の1件
type UserSearchResultResponse struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	DisplayName  string `json:"display_name"`
	Bio          string `json:"bio"`
	AvatarKey    string `json:"avatar_key"`
	IsMe         bool   `json:"is_me"`
	IsFollowing  bool   `json:"is_following"`
	IsFollowedBy bool   `json:"is_followed_by"`
}

type UserSearchResponse struct {
	Users []UserSearchResultResponse `json:"users"`
}
