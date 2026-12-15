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

/** フォロー・フォロワー一覧の1件 */
export interface FollowUser {
  id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_key: string;
  followed_at: string;
  is_me: boolean;
  is_following: boolean;
}

export interface FollowList {
  users: FollowUser[];
  next_cursor: string | null;
}

export type FollowListKind = 'followers' | 'following';
