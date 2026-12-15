package model

import "time"

// UserProfile はプロフィール画面用のユーザー情報（フォロー数と、見ている人との関係つき）
type UserProfile struct {
	User           User
	FollowerCount  int64
	FollowingCount int64
	IsFollowing    bool // 見ている人がこのユーザーをフォローしている
	IsFollowedBy   bool // このユーザーが見ている人をフォローしている
}

// FollowListItem はフォロー・フォロワー一覧の1件
type FollowListItem struct {
	User        User
	FollowedAt  time.Time // フォローした日時（一覧の並び順・ページングに使う）
	IsFollowing bool      // 見ている人がこのユーザーをフォローしている
}

// UserSearchItem はユーザー検索の1件
type UserSearchItem struct {
	User         User
	IsFollowing  bool // 見ている人がこのユーザーをフォローしている
	IsFollowedBy bool // このユーザーが見ている人をフォローしている
}
