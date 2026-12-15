// ユーザー検索：入力が止まってから検索し、古い結果で上書きしないようにする
import { useCallback, useEffect, useState } from 'react';

import { useAuth } from '../auth/AuthProvider';
import { follow, searchUsers, toFollowErrorMessage, unfollow } from './followsApi';
import type { SearchUser } from './types';

const DEBOUNCE_MS = 300;

/** 検索に使う文字列（前後の空白と先頭の @ を除く） */
export function normalizeQuery(query: string): string {
  return query.trim().replace(/^@/, '').trim();
}

export function useUserSearch() {
  const { authorizedRequest } = useAuth();
  const [query, setQuery] = useState('');
  const [results, setResults] = useState<SearchUser[]>([]);
  // 結果がどの検索語のものか（入力中の語と違えば「検索中」）
  const [resultQuery, setResultQuery] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [pendingIds, setPendingIds] = useState<Set<string>>(new Set());

  const normalized = normalizeQuery(query);

  useEffect(() => {
    if (normalized === '') {
      setResults([]);
      setResultQuery('');
      setError(null);
      return;
    }
    const controller = new AbortController();
    const timer = setTimeout(() => {
      searchUsers(authorizedRequest, normalized, controller.signal)
        .then((users) => {
          setResults(users);
          setResultQuery(normalized);
          setError(null);
        })
        .catch((err) => {
          if (controller.signal.aborted) return;
          setError(toFollowErrorMessage(err, '検索できませんでした'));
          setResultQuery(normalized);
        });
    }, DEBOUNCE_MS);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [authorizedRequest, normalized]);

  const toggleFollow = useCallback(
    async (target: SearchUser) => {
      setPendingIds((prev) => new Set(prev).add(target.id));
      setError(null);
      try {
        const profile = target.is_following
          ? await unfollow(authorizedRequest, target.id)
          : await follow(authorizedRequest, target.id);
        setResults((prev) => prev.map((u) => (u.id === target.id ? { ...u, is_following: profile.is_following } : u)));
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
    query,
    setQuery,
    normalized,
    results,
    searching: normalized !== '' && resultQuery !== normalized,
    error,
    pendingIds,
    toggleFollow,
  };
}
