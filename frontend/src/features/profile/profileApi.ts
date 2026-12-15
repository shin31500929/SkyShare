// 自分のプロフィールを編集するAPI（PATCH /auth/me）

import { ApiError } from '../auth/authApi';
import type { AuthorizedRequest } from '../auth/AuthProvider';
import type { User } from '../auth/types';

export const USERNAME_PATTERN = /^[a-zA-Z0-9_]{3,30}$/;
export const MAX_DISPLAY_NAME_LENGTH = 50;
export const MAX_BIO_LENGTH = 500;

/** 初回ログイン時に自動で付く仮のユーザー名（user_ + 16進12桁）か */
export function isTemporaryUsername(username: string): boolean {
  return /^user_[0-9a-f]{12}$/.test(username);
}

export interface ProfileInput {
  username?: string;
  display_name?: string;
  bio?: string;
}

/** 送った項目だけを更新し、更新後のユーザーを返す */
export function updateMyProfile(req: AuthorizedRequest, input: ProfileInput): Promise<User> {
  return req<User>('/auth/me', { method: 'PATCH', body: JSON.stringify(input) });
}

/** サーバーと同じ数え方（絵文字なども1文字）で文字数を数える */
export function countChars(value: string): number {
  return [...value].length;
}

export interface ProfileErrors {
  username?: string;
  display_name?: string;
  bio?: string;
}

/** 送信前の入力チェック（サーバー側と同じルール） */
export function validateProfile(input: Required<ProfileInput>): ProfileErrors {
  const errors: ProfileErrors = {};
  const username = input.username.trim();
  if (!USERNAME_PATTERN.test(username)) {
    errors.username = '3〜30文字の半角英数字と _ だけが使えます';
  }
  const displayName = input.display_name.trim();
  if (displayName === '') {
    errors.display_name = '表示名を入力してください';
  } else if (countChars(displayName) > MAX_DISPLAY_NAME_LENGTH) {
    errors.display_name = `${MAX_DISPLAY_NAME_LENGTH}文字以内にしてください`;
  }
  if (countChars(input.bio.trim()) > MAX_BIO_LENGTH) {
    errors.bio = `${MAX_BIO_LENGTH}文字以内にしてください`;
  }
  return errors;
}

/** 保存エラーを画面表示用の日本語にする */
export function toProfileErrorMessage(err: unknown): string {
  if (err instanceof ApiError) {
    switch (err.status) {
      case 0:
      case 401:
        return err.message;
      case 400:
        return `入力内容を確認してください（${err.message}）`;
      case 409:
        return 'このユーザー名はすでに使われています。別の名前にしてください。';
      default:
        return `保存できませんでした (${err.status})`;
    }
  }
  return err instanceof Error ? err.message : '保存できませんでした。';
}
