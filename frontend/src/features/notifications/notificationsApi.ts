// 通知の設定（GET / PATCH /settings/notifications）

import type { AuthorizedRequest } from '../auth/AuthProvider';

export interface NotificationSettings {
  /** 時間帯の通知（日の出・日の入り、昼・夜のランダムな時刻） */
  time_slots: boolean;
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
