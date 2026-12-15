// Google / X のログインフロー
// 1. ログイン画面をポップアップ（Web）またはブラウザ（アプリ）で開く
// 2. 返ってきたIDトークン（Google）または認可コード（X）をバックエンドに送る
// 3. バックエンドがSkyShareのトークンを発行する

import * as AuthSession from 'expo-auth-session';
import { useCallback, useEffect, useState } from 'react';
import { Platform } from 'react-native';

import { config } from '../../shared/config';
import { toLoginErrorMessage } from './authApi';
import { useAuth } from './AuthProvider';
import { createNonce, type Nonce } from './nonce';
import { oauthRedirectUri } from './redirectUri';
import type { OAuthCredential } from './types';

const googleDiscovery: AuthSession.DiscoveryDocument = {
  authorizationEndpoint: 'https://accounts.google.com/o/oauth2/v2/auth',
};

const xDiscovery: AuthSession.DiscoveryDocument = {
  authorizationEndpoint: 'https://x.com/i/oauth2/authorize',
};

// /2/users/me の取得に必要な最小限のスコープ
const X_SCOPES = ['users.read', 'tweet.read'];

export interface OAuthLogin {
  /** クライアントIDが設定されていて、このプラットフォームで使えるか */
  available: boolean;
  /** 使えない理由（available が false のとき） */
  unavailableReason?: string;
  /** ログイン画面を開く準備ができたか */
  ready: boolean;
  inProgress: boolean;
  error: string | null;
  start: () => Promise<void>;
}

/** 認可レスポンスを受け取ってバックエンドへログインするまでの共通処理 */
function useLoginRunner() {
  const { signIn } = useAuth();
  const [inProgress, setInProgress] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const run = useCallback(
    async (prompt: () => Promise<OAuthCredential | null>) => {
      setInProgress(true);
      setError(null);
      try {
        const credential = await prompt();
        if (credential) {
          await signIn(credential);
        }
      } catch (err) {
        setError(toLoginErrorMessage(err));
      } finally {
        setInProgress(false);
      }
    },
    [signIn],
  );

  return { run, inProgress, error };
}

function resultError(result: AuthSession.AuthSessionResult): Error | null {
  if (result.type === 'error') {
    return new Error(result.error?.description ?? result.error?.message ?? 'ログイン画面でエラーが発生しました。');
  }
  return null;
}

export function useGoogleLogin(): OAuthLogin {
  const { run, inProgress, error } = useLoginRunner();
  const [nonce, setNonce] = useState<Nonce | null>(null);

  // ネイティブアプリのGoogleログインは別途対応する（Googleがカスタムスキームへのリダイレクトを制限しているため）
  const isWeb = Platform.OS === 'web';
  const available = isWeb && config.googleWebClientId !== '';

  useEffect(() => {
    if (!nonce) {
      createNonce().then(setNonce);
    }
  }, [nonce]);

  const [request, , promptAsync] = AuthSession.useAuthRequest(
    {
      clientId: config.googleWebClientId,
      redirectUri: oauthRedirectUri('google'),
      responseType: AuthSession.ResponseType.IdToken,
      scopes: ['openid', 'profile', 'email'],
      usePKCE: false,
      prompt: AuthSession.Prompt.SelectAccount,
      extraParams: { nonce: nonce?.hashed ?? '' },
    },
    available && nonce ? googleDiscovery : null,
  );

  const start = useCallback(
    () =>
      run(async () => {
        if (!request || !nonce) return null;
        // ポップアップがブロックされないよう、クリック直後に開く
        const result = await promptAsync();
        // 同じnonceを使い回さない
        setNonce(null);
        const err = resultError(result);
        if (err) throw err;
        if (result.type !== 'success') return null; // キャンセル

        const idToken = result.params.id_token;
        if (!idToken) throw new Error('GoogleからIDトークンを受け取れませんでした。');
        return { provider: 'google', id_token: idToken, nonce: nonce.raw };
      }),
    [run, request, nonce, promptAsync],
  );

  return {
    available,
    unavailableReason: !isWeb
      ? 'アプリ版のGoogleログインは準備中です'
      : !available
        ? 'EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID が未設定です'
        : undefined,
    ready: request !== null,
    inProgress,
    error,
    start,
  };
}

export function useXLogin(): OAuthLogin {
  const { run, inProgress, error } = useLoginRunner();
  const available = config.xClientId !== '';
  const redirectUri = oauthRedirectUri('x');

  const [request, , promptAsync] = AuthSession.useAuthRequest(
    {
      clientId: config.xClientId,
      redirectUri,
      responseType: AuthSession.ResponseType.Code,
      scopes: X_SCOPES,
      usePKCE: true,
    },
    available ? xDiscovery : null,
  );

  const start = useCallback(
    () =>
      run(async () => {
        if (!request) return null;
        const result = await promptAsync();
        const err = resultError(result);
        if (err) throw err;
        if (result.type !== 'success') return null; // キャンセル

        const code = result.params.code;
        if (!code || !request.codeVerifier) throw new Error('Xから認可コードを受け取れませんでした。');
        // 認可リクエストと同じ redirect_uri をそのまま送る（完全一致が必要）
        return { provider: 'x', code, code_verifier: request.codeVerifier, redirect_uri: redirectUri };
      }),
    [run, request, promptAsync, redirectUri],
  );

  return {
    available,
    unavailableReason: available ? undefined : 'EXPO_PUBLIC_X_CLIENT_ID が未設定です',
    ready: request !== null,
    inProgress,
    error,
    start,
  };
}
