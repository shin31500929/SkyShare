// プッシュ通知：通知の許可をもらい、この端末のExpoプッシュトークンをサーバーに登録する
// （Webには届かない。スマホの開発ビルド／本番ビルドで使う）

import Constants from 'expo-constants';
import * as Location from 'expo-location';
import * as Notifications from 'expo-notifications';
import { Platform } from 'react-native';

import type { AuthorizedRequest } from '../auth/AuthProvider';
import { deviceTimeZone } from '../posts/postsApi';

export const pushSupported = Platform.OS === 'ios' || Platform.OS === 'android';

/** サーバーから送る時間帯の通知のAndroidチャンネル（backend の notify と合わせる） */
const TIME_SLOT_CHANNEL = 'time-slots';

export type PushStatus =
  | 'registered' // この端末に通知が届く
  | 'unsupported' // Webなど
  | 'denied' // 端末の設定で通知が許可されていない
  | 'not-asked' // まだ許可を聞いていない
  | 'no-project' // EASのプロジェクトIDが無く、トークンを発行できない
  | 'failed';

if (pushSupported) {
  // アプリを開いているときも通知を表示する
  Notifications.setNotificationHandler({
    handleNotification: async () => ({
      shouldShowBanner: true,
      shouldShowList: true,
      shouldPlaySound: true,
      shouldSetBadge: false,
    }),
  });
}

// 登録したトークン（ログアウト時にサーバーから外すため）
let registeredToken: string | null = null;

function easProjectId(): string | undefined {
  const extra = Constants.expoConfig?.extra as { eas?: { projectId?: string } } | undefined;
  return extra?.eas?.projectId ?? Constants.easConfig?.projectId;
}

/** 位置情報が許可済みなら、最後に分かっている位置（日の出・日の入りの通知用）。新しく許可は求めない */
async function lastKnownLocation(): Promise<{ latitude: number; longitude: number } | null> {
  try {
    const permission = await Location.getForegroundPermissionsAsync();
    if (!permission.granted) return null;
    const position = await Location.getLastKnownPositionAsync();
    return position ? { latitude: position.coords.latitude, longitude: position.coords.longitude } : null;
  } catch {
    return null;
  }
}

/**
 * 通知を受け取れるようにする。askPermission が false なら、まだ許可を聞いていないときは何もしない
 */
export async function registerForPush(req: AuthorizedRequest, askPermission: boolean): Promise<PushStatus> {
  if (!pushSupported) return 'unsupported';

  try {
    if (Platform.OS === 'android') {
      await Notifications.setNotificationChannelAsync(TIME_SLOT_CHANNEL, {
        name: '空を撮る時間のお知らせ',
        importance: Notifications.AndroidImportance.HIGH,
      });
    }

    let permission = await Notifications.getPermissionsAsync();
    if (!permission.granted) {
      if (!permission.canAskAgain) return 'denied';
      if (!askPermission) return 'not-asked';
      permission = await Notifications.requestPermissionsAsync();
      if (!permission.granted) return 'denied';
    }

    const projectId = easProjectId();
    if (!projectId) {
      console.warn('EASのプロジェクトIDが無いため、プッシュ通知のトークンを発行できません（npx eas-cli init）');
      return 'no-project';
    }
    const { data: token } = await Notifications.getExpoPushTokenAsync({ projectId });

    await req<void>('/devices/push-token', {
      method: 'PUT',
      body: JSON.stringify({
        token,
        platform: Platform.OS,
        time_zone: deviceTimeZone(),
        ...((await lastKnownLocation()) ?? {}),
      }),
    });
    registeredToken = token;
    return 'registered';
  } catch (err) {
    console.warn('プッシュ通知を設定できませんでした', err);
    return 'failed';
  }
}

/** ログアウトする前に、この端末へ通知が届かないようにする（失敗してもログアウトは続ける） */
export async function unregisterPush(req: AuthorizedRequest): Promise<void> {
  if (!registeredToken) return;
  const token = registeredToken;
  registeredToken = null;
  await req<void>('/devices/push-token', { method: 'DELETE', body: JSON.stringify({ token }) }).catch((err) =>
    console.warn('通知の登録を解除できませんでした', err),
  );
}

/** 通知をタップしたときに開く画面（サーバーが data.url に入れる） */
export function urlFromNotification(response: Notifications.NotificationResponse | null): string | null {
  const url = response?.notification.request.content.data?.url;
  return typeof url === 'string' && url.startsWith('/') ? url : null;
}
