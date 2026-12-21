// OAuthのリダイレクト先
// X・Googleに登録したURLと1文字でも違うとエラーになるので、ここで一元管理する

import { Platform } from 'react-native';

import { config } from '../../shared/config';

/** ネイティブアプリのスキーム（app.json の scheme と同じ） */
export const APP_SCHEME = 'skyshare';

export function oauthRedirectUri(provider: 'google' | 'x'): string {
  if (Platform.OS === 'web') {
    // 例：http://localhost:8081/oauth/x
    return `${window.location.origin}/oauth/${provider}`;
  }
  if (provider === 'google') {
    // Googleは独自スキームを許可せず、iOSクライアントIDを逆順にしたスキームだけを受け付ける
    // 例：com.googleusercontent.apps.123-abc:/oauth/google（スラッシュは1つ）
    return `${config.googleIosClientId.split('.').reverse().join('.')}:/oauth/${provider}`;
  }
  // 例：skyshare://oauth/x
  return `${APP_SCHEME}://oauth/${provider}`;
}
