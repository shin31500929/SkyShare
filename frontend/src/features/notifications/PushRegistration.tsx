// ログイン中は通知の登録を保ち、通知をタップしたら関係する画面を開く
import * as Notifications from 'expo-notifications';
import { router, type Href } from 'expo-router';
import { useEffect } from 'react';

import { useAuth } from '../auth/AuthProvider';
import { getNotificationSettings, wantsPush } from './notificationsApi';
import { pushSupported, registerForPush, urlFromNotification } from './push';

export function PushRegistration() {
  const { state, authorizedRequest } = useAuth();
  const userId = state.status === 'signedIn' ? state.user.id : null;

  // ログインしたら（アプリを開くたびに）登録し直す。タイムゾーンや位置が変わっていても追いつく
  useEffect(() => {
    if (!pushSupported || !userId) return;
    getNotificationSettings(authorizedRequest)
      .then((settings) => (wantsPush(settings) ? registerForPush(authorizedRequest, true) : null))
      .catch((err) => console.warn('通知の設定を確認できませんでした', err));
  }, [authorizedRequest, userId]);

  // 通知をタップして開いたら、サーバーが指定した画面へ（時間帯→投稿画面、おすそわけ→投稿者）
  const lastResponse = pushSupported ? Notifications.useLastNotificationResponse() : null;
  useEffect(() => {
    const url = urlFromNotification(lastResponse ?? null);
    if (url && userId) {
      router.push(url as Href);
    }
  }, [lastResponse, userId]);

  return null;
}
