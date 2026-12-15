// タイムライン（新着投稿）の読み込み・追加読み込み・削除

import { useCallback, useRef, useState } from 'react';

import { useAuth } from '../auth/AuthProvider';
import { deletePost as deletePostApi, listPosts, toPostErrorMessage } from './postsApi';
import type { Post } from './types';

export function useTimeline() {
  const { authorizedRequest } = useAuth();
  const [posts, setPosts] = useState<Post[]>([]);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const busy = useRef(false);

  /** 最新から読み直す */
  const refresh = useCallback(async () => {
    if (busy.current) return;
    busy.current = true;
    setRefreshing(true);
    setError(null);
    try {
      const page = await listPosts(authorizedRequest);
      setPosts(page.posts);
      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toPostErrorMessage(err, '投稿を読み込めませんでした'));
    } finally {
      busy.current = false;
      setRefreshing(false);
      setLoaded(true);
    }
  }, [authorizedRequest]);

  /** 続きを読む */
  const loadMore = useCallback(async () => {
    if (busy.current || !nextCursor) return;
    busy.current = true;
    setLoadingMore(true);
    try {
      const page = await listPosts(authorizedRequest, nextCursor);
      setPosts((prev) => {
        const seen = new Set(prev.map((p) => p.id));
        return [...prev, ...page.posts.filter((p) => !seen.has(p.id))];
      });
      setNextCursor(page.next_cursor);
    } catch (err) {
      setError(toPostErrorMessage(err, '投稿を読み込めませんでした'));
    } finally {
      busy.current = false;
      setLoadingMore(false);
    }
  }, [authorizedRequest, nextCursor]);

  /** 自分の投稿を削除する。失敗したらエラーメッセージを返す */
  const remove = useCallback(
    async (id: string): Promise<string | null> => {
      try {
        await deletePostApi(authorizedRequest, id);
        setPosts((prev) => prev.filter((p) => p.id !== id));
        return null;
      } catch (err) {
        return toPostErrorMessage(err, '削除できませんでした');
      }
    },
    [authorizedRequest],
  );

  return { posts, loaded, refreshing, loadingMore, hasMore: nextCursor !== null, error, refresh, loadMore, remove };
}
