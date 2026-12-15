// フォローAPI（/users/:id/profile, /users/:id/follow, /users/:id/followers, /users/:id/following）

import { ApiError } from '../auth/authApi';
import type { AuthorizedRequest } from '../auth/AuthProvider';
import type { FollowList, FollowListKind, UserProfile } from './types';

const userPath = (id: string) => `/users/${encodeURIComponent(id)}`;

export function getProfile(req: AuthorizedRequest, userId: string): Promise<UserProfile> {
  return req<UserProfile>(`${userPath(userId)}/profile`);
}

/** フォローする（すでにフォロー済みでも成功）。更新後のプロフィールが返る */
export function follow(req: AuthorizedRequest, userId: string): Promise<UserProfile> {
  return req<UserProfile>(`${userPath(userId)}/follow`, { method: 'PUT' });
}

/** フォローを解除する（フォローしていなくても成功）。更新後のプロフィールが返る */
export function unfollow(req: AuthorizedRequest, userId: string): Promise<UserProfile> {
  return req<UserProfile>(`${userPath(userId)}/follow`, { method: 'DELETE' });
}

export function listFollows(
  req: AuthorizedRequest,
  userId: string,
  kind: FollowListKind,
  cursor?: string | null,
): Promise<FollowList> {
  const params = new URLSearchParams({ limit: '30' });
  if (cursor) params.set('cursor', cursor);
  return req<FollowList>(`${userPath(userId)}/${kind}?${params.toString()}`);
}

/** フォローまわりのエラーを画面表示用の日本語にする */
export function toFollowErrorMessage(err: unknown, fallback: string): string {
  if (err instanceof ApiError) {
    switch (err.status) {
      case 0:
      case 401:
        return err.message;
      case 400:
        return `操作できませんでした（${err.message}）`;
      case 404:
        return 'ユーザーが見つかりませんでした。';
      default:
        return `${fallback} (${err.status})`;
    }
  }
  return err instanceof Error ? err.message : fallback;
}
