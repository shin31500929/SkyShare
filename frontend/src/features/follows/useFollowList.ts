// フォロワー / フォロー中一覧の読み込み・追加読み込み・一覧上でのフォロー切り替え

import { useCallback, useRef, useState } from 'react';

import { useAuth } from '../auth/AuthProvider';
import { follow, listFollows, toFollowErrorMessage, unfollow } from './followsApi';
import type { FollowListKind, FollowUser } from './types';

export function useFollowList(userId: string, kind: FollowListKind) {
  const { authorizedRequest } = useAuth();
  const [users, setUsers] = useState<FollowUser[]>([]);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [pendingIds, setPendingIds] = useState<ReadonlySet<string>>(new Set());
  const busy = useRef(false);

  const refresh = useCallback(async () => {
    if (busy.current) return;
    busy.current = true;
    setRefreshing(true);
    setError(null);
    try {
      const page = await listFollows(authorizedRequest, userId, kind);
      setUsers(page.users);
      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toFollowErrorMessage(err, '一覧を読み込めませんでした'));
    } finally {
      busy.current = false;
      setRefreshing(false);
      setLoaded(true);
    }
  }, [authorizedRequest, userId, kind]);

  const loadMore = useCallback(async () => {
    if (busy.current || !nextCursor) return;
    busy.current = true;
    setLoadingMore(true);
    try {
      const page = await listFollows(authorizedRequest, userId, kind, nextCursor);
      setUsers((prev) => {
        const seen = new Set(prev.map((u) => u.id));
        return [...prev, ...page.users.filter((u) => !seen.has(u.id))];
      });
      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toFollowErrorMessage(err, '一覧を読み込めませんでした'));
    } finally {
      busy.current = false;
      setLoadingMore(false);
    }
  }, [authorizedRequest, userId, kind, nextCursor]);

  /** 一覧のユーザーをフォロー / 解除する */
  const toggleFollow = useCallback(
    async (target: FollowUser) => {
      setPendingIds((prev) => new Set(prev).add(target.id));
      setError(null);
      try {
        const profile = target.is_following
          ? await unfollow(authorizedRequest, target.id)
          : await follow(authorizedRequest, target.id);
        setUsers((prev) => prev.map((u) => (u.id === target.id ? { ...u, is_following: profile.is_following } : u)));
      } catch (err) {
        setError(toFollowErrorMessage(err, 'フォローを変更できませんでした'));
      } finally {
        setPendingIds((prev) => {
          const next = new Set(prev);
          next.delete(target.id);
          return next;
        });
      }
    },
    [authorizedRequest],
  );

  return {
    users,
    loaded,
    refreshing,
    loadingMore,
    hasMore: nextCursor !== null,
    error,
    pendingIds,
    refresh,
    loadMore,
    toggleFollow,
  };
}
