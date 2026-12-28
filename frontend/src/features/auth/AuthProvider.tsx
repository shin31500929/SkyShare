// ログイン状態を管理するContext
// アクセストークンはメモリだけに持ち、リフレッシュトークンを端末に保存して起動時に復元する

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from 'react';

import { ApiError, fetchMe, loginWithOAuth, logout as logoutApi, refreshTokens, request } from './authApi';
import { unregisterPush } from '../notifications/push';
import { clearRefreshToken, loadRefreshToken, saveRefreshToken } from './tokenStorage';
import type { OAuthCredential, User } from './types';

type AuthState =
  /** offline：ログインは保存されているが、サーバーにつながらず復元できていない */
  | { status: 'loading'; offline?: boolean }
  | { status: 'signedOut' }
  | { status: 'signedIn'; user: User; accessToken: string; isNewUser: boolean };

/** ログイン中のユーザーとしてAPIを呼ぶ（アクセストークンが切れていたら1回だけ更新して再試行する） */
export type AuthorizedRequest = <T>(path: string, init?: RequestInit) => Promise<T>;

interface AuthContextValue {
  state: AuthState;
  signIn: (credential: OAuthCredential) => Promise<void>;
  signOut: () => Promise<void>;
  /** サーバーにつながらなかったとき、ログインの復元をやり直す */
  retryRestore: () => Promise<void>;
  authorizedRequest: AuthorizedRequest;
  /** プロフィールを編集した後など、ログイン中のユーザー情報を差し替える */
  updateUser: (user: User) => void;
}

interface Session {
  accessToken: string;
  user: User;
}

const RETRY_INTERVAL_MS = 5000;

const AuthContext = createContext<AuthContextValue | null>(null);

// リフレッシュトークンは使うたびに入れ替わるため、同時に2回リフレッシュしないよう共有する
let restoringSession: Promise<Session | null> | null = null;
let refreshingAccessToken: Promise<string | null> | null = null;

/**
 * 保存済みのリフレッシュトークンで新しいアクセストークンを得る。
 * リフレッシュトークンが無い・無効なら null（ログアウト扱い）、通信エラーなどはそのまま投げる
 */
async function refreshAccessToken(): Promise<string | null> {
  const refreshToken = await loadRefreshToken();
  if (!refreshToken) return null;
  try {
    const tokens = await refreshTokens(refreshToken);
    await saveRefreshToken(tokens.refresh_token);
    return tokens.access_token;
  } catch (err) {
    if (err instanceof ApiError && (err.status === 400 || err.status === 401)) {
      await clearRefreshToken();
      return null;
    }
    throw err;
  }
}

/**
 * 保存済みのログインを復元する。ログインが無い・無効なら null。
 * サーバーにつながらないときは例外を投げ、保存済みのログインは消さない（つながったら復元できるように）
 */
async function restoreSession(): Promise<Session | null> {
  const accessToken = await refreshAccessToken();
  if (!accessToken) return null;
  try {
    return { accessToken, user: await fetchMe(accessToken) };
  } catch (err) {
    // アカウントが無くなっている
    if (err instanceof ApiError && (err.status === 401 || err.status === 404)) {
      await clearRefreshToken();
      return null;
    }
    throw err;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: 'loading' });

  // コールバックから常に最新のアクセストークンを参照できるようにする
  const accessTokenRef = useRef<string | null>(null);
  accessTokenRef.current = state.status === 'signedIn' ? state.accessToken : null;

  // 復元できなかったら offline にして、つながるまで繰り返す
  const mounted = useRef(true);
  const restore = useCallback(async () => {
    const attempt = (restoringSession ??= restoreSession());
    try {
      const session = await attempt;
      if (!mounted.current) return;
      setState((prev) => {
        if (prev.status !== 'loading') return prev;
        return session ? { status: 'signedIn', ...session, isNewUser: false } : { status: 'signedOut' };
      });
    } catch (err) {
      console.warn('サーバーに接続できず、ログインを復元できませんでした', err);
      if (restoringSession === attempt) restoringSession = null;
      if (!mounted.current) return;
      setState((prev) => (prev.status === 'loading' ? { status: 'loading', offline: true } : prev));
    }
  }, []);

  useEffect(() => {
    mounted.current = true;
    restore();
    return () => {
      mounted.current = false;
    };
  }, [restore]);

  const offline = state.status === 'loading' && state.offline === true;
  useEffect(() => {
    if (!offline) return;
    const timer = setInterval(restore, RETRY_INTERVAL_MS);
    return () => clearInterval(timer);
  }, [offline, restore]);

  const signIn = useCallback(async (credential: OAuthCredential) => {
    const result = await loginWithOAuth(credential);
    await saveRefreshToken(result.refresh_token);
    restoringSession = null;
    setState({
      status: 'signedIn',
      user: result.user,
      accessToken: result.access_token,
      isNewUser: result.is_new_user,
    });
  }, []);

  const signOut = useCallback(async () => {
    // この端末に通知が届かないようにしてから（ログイン中のトークンが必要）
    if (accessTokenRef.current) {
      const token = accessTokenRef.current;
      await unregisterPush((path, init = {}) =>
        request(path, { ...init, headers: { ...init.headers, Authorization: `Bearer ${token}` } }),
      );
    }
    const refreshToken = await loadRefreshToken();
    if (refreshToken) {
      // サーバー側の失効に失敗しても、端末からは必ずログアウトする
      await logoutApi(refreshToken).catch((err) => console.warn('ログアウトAPIに失敗しました', err));
    }
    await clearRefreshToken();
    restoringSession = null;
    setState({ status: 'signedOut' });
  }, []);

  const authorizedRequest = useCallback(async <T,>(path: string, init: RequestInit = {}): Promise<T> => {
    const send = (token: string) =>
      request<T>(path, { ...init, headers: { ...init.headers, Authorization: `Bearer ${token}` } });

    const token = accessTokenRef.current;
    if (!token) {
      throw new ApiError(401, 'ログインしてください。');
    }

    try {
      return await send(token);
    } catch (err) {
      if (!(err instanceof ApiError) || err.status !== 401) throw err;
    }

    // アクセストークンの期限切れ：更新して1回だけ再試行する
    refreshingAccessToken ??= refreshAccessToken().finally(() => {
      refreshingAccessToken = null;
    });
    const newToken = await refreshingAccessToken;
    if (!newToken) {
      setState({ status: 'signedOut' });
      throw new ApiError(401, 'ログインの有効期限が切れました。もう一度ログインしてください。');
    }
    accessTokenRef.current = newToken;
    setState((prev) => (prev.status === 'signedIn' ? { ...prev, accessToken: newToken } : prev));
    return send(newToken);
  }, []);

  const updateUser = useCallback((user: User) => {
    // プロフィールを設定したら「仮のユーザー名です」の案内は出さない
    setState((prev) => (prev.status === 'signedIn' ? { ...prev, user, isNewUser: false } : prev));
  }, []);

  const value = useMemo(
    () => ({ state, signIn, signOut, retryRestore: restore, authorizedRequest, updateUser }),
    [state, signIn, signOut, restore, authorizedRequest, updateUser],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth は AuthProvider の内側で使ってください');
  }
  return ctx;
}
