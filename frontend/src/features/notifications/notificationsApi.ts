// 通知の設定（GET / PATCH /settings/notifications）

import type { AuthorizedRequest } from '../auth/AuthProvider';

export interface NotificationSettings {
  /** 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻） */
  time_slots: boolean;
  /** おすそわけ通知（相互フォローの人の投稿） */
  osusowake: boolean;
  /** 1年前の空のお知らせ */
  memories: boolean;
  /** 23時〜7時はおすそわけを受け取らない */
  quiet_hours: boolean;
}

/** どれか1つでもオンなら、この端末を通知先に登録しておく */
export function wantsPush(settings: NotificationSettings): boolean {
  return settings.time_slots || settings.osusowake || settings.memories;
}

export function getNotificationSettings(req: AuthorizedRequest): Promise<NotificationSettings> {
  return req<NotificationSettings>('/settings/notifications');
}

export function updateNotificationSettings(
  req: AuthorizedRequest,
  input: Partial<NotificationSettings>,
): Promise<NotificationSettings> {
  return req<NotificationSettings>('/settings/notifications', { method: 'PATCH', body: JSON.stringify(input) });
}
