// バックエンドの認証API（/auth/*）を呼び出す

import { config } from '../../shared/config';
import type { LoginResponse, OAuthCredential, TokenPair, User } from './types';

export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
    /** サーバーが返すエラーの種類（例：outside_time_slot） */
    public readonly code?: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

export async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`${config.apiBaseUrl}${path}`, {
      ...init,
      headers: {
        'Content-Type': 'application/json',
        ...init.headers,
      },
    });
  } catch {
    throw new ApiError(0, 'サーバーに接続できませんでした。バックエンドが起動しているか確認してください。');
  }

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as { error?: string; code?: string } | null;
    throw new ApiError(response.status, body?.error ?? `リクエストに失敗しました (${response.status})`, body?.code);
  }

  if (response.status === 204) {
    return undefined as T;
  }
  return (await response.json()) as T;
}

export function loginWithOAuth(credential: OAuthCredential): Promise<LoginResponse> {
  const { provider, ...body } = credential;
  return request<LoginResponse>(`/auth/oauth/${provider}`, {
    method: 'POST',
    body: JSON.stringify(body),
  });
}

export function refreshTokens(refreshToken: string): Promise<TokenPair> {
  return request<TokenPair>('/auth/refresh', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
}

export async function logout(refreshToken: string): Promise<void> {
  await request<unknown>('/auth/logout', {
    method: 'POST',
    body: JSON.stringify({ refresh_token: refreshToken }),
  });
}

export function fetchMe(accessToken: string): Promise<User> {
  return request<User>('/auth/me', {
    headers: { Authorization: `Bearer ${accessToken}` },
  });
}

/** サーバーが返すエラーを画面表示用の日本語にする */
export function toLoginErrorMessage(err: unknown): string {
  if (err instanceof ApiError) {
    switch (err.status) {
      case 0:
        return err.message;
      case 401:
        return '認証に失敗しました。もう一度お試しください。';
      case 404:
        return 'このログイン方法はサーバーで有効になっていません（クライアントIDの設定を確認してください）。';
      case 502:
        return 'ログイン先のサービスに接続できませんでした。時間をおいて再度お試しください。';
      default:
        return `ログインに失敗しました (${err.status})`;
    }
  }
  return err instanceof Error ? err.message : 'ログインに失敗しました。';
}
