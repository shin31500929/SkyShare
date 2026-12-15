// OAuthのリダイレクト先
// X・Googleに登録したURLと1文字でも違うとエラーになるので、ここで一元管理する

import { Platform } from 'react-native';

/** ネイティブアプリのスキーム（app.json の scheme と同じ） */
export const APP_SCHEME = 'skyshare';

export function oauthRedirectUri(provider: 'google' | 'x'): string {
  if (Platform.OS === 'web') {
    // 例：http://localhost:8081/oauth/x
    return `${window.location.origin}/oauth/${provider}`;
  }
  // 例：skyshare://oauth/x
  return `${APP_SCHEME}://oauth/${provider}`;
}
