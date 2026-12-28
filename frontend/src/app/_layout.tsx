import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import * as WebBrowser from 'expo-web-browser';
import { Platform } from 'react-native';

import { AuthProvider } from '../features/auth/AuthProvider';
import { OfflineNotice } from '../features/auth/OfflineNotice';
import { PushRegistration } from '../features/notifications/PushRegistration';
import { CenteredMessage } from '../shared/components/CenteredMessage';

// Webでログイン用ポップアップがリダイレクトで戻ってきたとき、結果を元のウィンドウに渡す
// （元のウィンドウがポップアップを閉じる）
const isAuthPopup = Platform.OS === 'web' && WebBrowser.maybeCompleteAuthSession().type === 'success';

export default function RootLayout() {
  if (isAuthPopup) {
    return <CenteredMessage message="ログイン処理中…" />;
  }

  return (
    <AuthProvider>
      <StatusBar style="dark" />
      <PushRegistration />
      <Stack screenOptions={{ headerShown: false }} />
      <OfflineNotice />
    </AuthProvider>
  );
}
