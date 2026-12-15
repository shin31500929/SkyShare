// ログイン状態を管理するContext
// アクセストークンはメモリだけに持ち、リフレッシュトークンを端末に保存して起動時に復元する

import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react';

import { fetchMe, loginWithOAuth, logout as logoutApi, refreshTokens } from './authApi';
import { clearRefreshToken, loadRefreshToken, saveRefreshToken } from './tokenStorage';
import type { OAuthCredential, TokenPair, User } from './types';

type AuthState =
  | { status: 'loading' }
  | { status: 'signedOut' }
  | { status: 'signedIn'; user: User; accessToken: string; isNewUser: boolean };

interface AuthContextValue {
  state: AuthState;
  signIn: (credential: OAuthCredential) => Promise<void>;
  signOut: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue | null>(null);

// リフレッシュトークンは使うたびに入れ替わるため、同時に2回リフレッシュしないよう共有する
let restoringSession: Promise<{ tokens: TokenPair; user: User } | null> | null = null;

async function restoreSession(): Promise<{ tokens: TokenPair; user: User } | null> {
  const refreshToken = await loadRefreshToken();
  if (!refreshToken) return null;

  try {
    const tokens = await refreshTokens(refreshToken);
    await saveRefreshToken(tokens.refresh_token);
    const user = await fetchMe(tokens.access_token);
    return { tokens, user };
  } catch (err) {
    console.warn('セッションを復元できませんでした', err);
    await clearRefreshToken();
    return null;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<AuthState>({ status: 'loading' });

  useEffect(() => {
    let cancelled = false;
    restoringSession ??= restoreSession();
    restoringSession.then((session) => {
      if (cancelled) return;
      setState(
        session
          ? { status: 'signedIn', user: session.user, accessToken: session.tokens.access_token, isNewUser: false }
          : { status: 'signedOut' },
      );
    });
    return () => {
      cancelled = true;
    };
  }, []);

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
    const refreshToken = await loadRefreshToken();
    if (refreshToken) {
      // サーバー側の失効に失敗しても、端末からは必ずログアウトする
      await logoutApi(refreshToken).catch((err) => console.warn('ログアウトAPIに失敗しました', err));
    }
    await clearRefreshToken();
    restoringSession = null;
    setState({ status: 'signedOut' });
  }, []);

  const value = useMemo(() => ({ state, signIn, signOut }), [state, signIn, signOut]);

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error('useAuth は AuthProvider の内側で使ってください');
  }
  return ctx;
}
