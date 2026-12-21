// アプリ全体の設定値（EXPO_PUBLIC_* はビルド時に埋め込まれる公開値）

export const config = {
  apiBaseUrl: (process.env.EXPO_PUBLIC_API_BASE_URL ?? 'http://localhost:8080').replace(/\/+$/, ''),
  googleWebClientId: process.env.EXPO_PUBLIC_GOOGLE_WEB_CLIENT_ID ?? '',
  googleIosClientId: process.env.EXPO_PUBLIC_GOOGLE_IOS_CLIENT_ID ?? '',
  xClientId: process.env.EXPO_PUBLIC_X_CLIENT_ID ?? '',
};
