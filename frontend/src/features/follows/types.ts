/** プロフィール画面用のユーザー情報（GET /users/:id/profile） */
export interface UserProfile {
  id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_key: string;
  created_at: string;
  follower_count: number;
  following_count: number;
  is_me: boolean;
  /** 自分がこのユーザーをフォローしている */
  is_following: boolean;
  /** このユーザーが自分をフォローしている */
  is_followed_by: boolean;
}

/** 一覧に並べるユーザー（フォロー一覧・検索結果で共通） */
export interface UserSummary {
  id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_key: string;
  is_me: boolean;
  /** 自分がこのユーザーをフォローしている */
  is_following: boolean;
}

/** フォロー・フォロワー一覧の1件 */
export interface FollowUser extends UserSummary {
  followed_at: string;
}

/** ユーザー検索の1件（GET /search/users） */
export interface SearchUser extends UserSummary {
  /** このユーザーが自分をフォローしている */
  is_followed_by: boolean;
}

export interface FollowList {
  users: FollowUser[];
  next_cursor: string | null;
}

export type FollowListKind = 'followers' | 'following';
