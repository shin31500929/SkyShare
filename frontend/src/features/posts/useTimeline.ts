// タイムライン（新着投稿）の読み込み・追加読み込み・削除
// source を変えると（みんな ⇔ フォロー中 など）読み直す

import { useCallback, useEffect, useRef, useState } from 'react';

import { useAuth } from '../auth/AuthProvider';
import { deletePost as deletePostApi, listPosts, toPostErrorMessage, type PostSource } from './postsApi';
import type { Post } from './types';

export function useTimeline(source: PostSource) {
  const { authorizedRequest } = useAuth();
  const [posts, setPosts] = useState<Post[]>([]);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const busy = useRef(false);

  // source は毎回新しいオブジェクトになりがちなので、中身が同じなら同じものとして扱う
  const sourceKey = source.kind === 'user' ? `user:${source.userId}` : source.kind;
  const sourceRef = useRef(source);
  sourceRef.current = source;
  // 読み込み中に source が変わったら、古い結果は捨てる
  const generation = useRef(0);

  /** 最新から読み直す */
  const refresh = useCallback(async () => {
    if (busy.current) return;
    busy.current = true;
    const gen = generation.current;
    setRefreshing(true);
    setError(null);
    try {
      const page = await listPosts(authorizedRequest, sourceRef.current);
      if (gen !== generation.current) return;
      setPosts(page.posts);
      setNextCursor(page.next_cursor);
    } catch (err) {
      if (gen !== generation.current) return;
      setError(toPostErrorMessage(err, '投稿を読み込めませんでした'));
    } finally {
      // 古い読み込みが終わっても、新しい読み込みの状態は変えない
      if (gen === generation.current) {
        busy.current = false;
        setRefreshing(false);
        setLoaded(true);
      }
    }
  }, [authorizedRequest]);

  // source が変わったら一覧を空にして読み直す（初回は画面側の useFocusEffect が読み込む）
  const firstSource = useRef(sourceKey);
  useEffect(() => {
    if (firstSource.current === sourceKey) return;
    firstSource.current = sourceKey;
    generation.current += 1;
    busy.current = false;
    setPosts([]);
    setNextCursor(null);
    setLoaded(false);
    refresh();
  }, [sourceKey, refresh]);

  /** 続きを読む */
  const loadMore = useCallback(async () => {
    if (busy.current || !nextCursor) return;
    busy.current = true;
    const gen = generation.current;
    setLoadingMore(true);
    try {
      const page = await listPosts(authorizedRequest, sourceRef.current, nextCursor);
      if (gen !== generation.current) return;
      setPosts((prev) => {
        const seen = new Set(prev.map((p) => p.id));
        return [...prev, ...page.posts.filter((p) => !seen.has(p.id))];
      });
      setNextCursor(page.next_cursor);
    } catch (err) {
      if (gen !== generation.current) return;
      setError(toPostErrorMessage(err, '投稿を読み込めませんでした'));
    } finally {
      if (gen === generation.current) {
        busy.current = false;
      }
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
