import { Redirect, Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { LoginButton } from '../features/auth/components/LoginButton';
import { useGoogleLogin, useXLogin } from '../features/auth/useOAuthLogin';
import { colors } from '../shared/theme/colors';
import { skyGradient } from '../shared/theme/sky';
import { resolveTimeSlot } from '../shared/utils/timeSlot';

export default function LoginScreen() {
  const { state } = useAuth();
  const google = useGoogleLogin();
  const x = useXLogin();

  if (state.status === 'signedIn') {
    return <Redirect href="/" />;
  }

  const busy = google.inProgress || x.inProgress;
  const error = google.error ?? x.error;

  return (
    <View style={styles.screen}>
      {/* iOSは画面のオプション、Androidは StatusBar で文字を白にする */}
      <Stack.Screen options={{ statusBarStyle: 'light' }} />
      <StatusBar style="light" />
      {/* 今の時間帯の空。下端が地平線になる */}
      <SafeAreaView
        edges={['top', 'left', 'right']}
        style={[styles.sky, { backgroundImage: skyGradient(resolveTimeSlot(new Date())) }]}
      >
        <View style={styles.hero}>
          <Text style={styles.title}>SkyShare</Text>
          <Text style={styles.tagline}>今日の空を、みんなとシェアしよう</Text>
        </View>
      </SafeAreaView>

      <SafeAreaView edges={['bottom', 'left', 'right']} style={styles.ground}>
        <View style={styles.buttons}>
          <LoginButton
            variant="google"
            mark="G"
            label="Googleでログイン"
            onPress={google.start}
            disabled={!google.available || !google.ready || busy}
            loading={google.inProgress}
            note={google.unavailableReason}
          />
          <LoginButton
            variant="x"
            mark="𝕏"
            label="Xでログイン"
            onPress={x.start}
            disabled={!x.available || !x.ready || busy}
            loading={x.inProgress}
            note={x.unavailableReason}
          />

          {error ? (
            <View style={styles.errorBox} accessibilityRole="alert">
              <Text style={styles.errorText}>{error}</Text>
            </View>
          ) : null}
        </View>

        <Text style={styles.footer}>{'はじめての方も、そのままログインすると\nアカウントが作成されます。'}</Text>
      </SafeAreaView>
    </View>
  );
}

const styles = StyleSheet.create({
  hero: {
    width: '100%',
    maxWidth: 420,
    alignSelf: 'center',
    paddingHorizontal: 24,
    paddingTop: 40,
    gap: 10,
  },
  title: {
    fontSize: 52,
    fontWeight: '700',
    color: '#FFFFFF',
    letterSpacing: -1.8,
  },
  tagline: {
    fontSize: 16,
    color: '#FFFFFF',
  },
  buttons: {
    gap: 12,
  },
  errorBox: {
    backgroundColor: colors.errorBackground,
    borderRadius: 12,
    padding: 12,
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
  footer: {
    fontSize: 13,
    lineHeight: 19,
    color: colors.subText,
    textAlign: 'center',
  },
  screen: {
    flex: 1,
    backgroundColor: colors.background,
  },
  sky: {
    flex: 1,
  },
  ground: {
    width: '100%',
    maxWidth: 420,
    alignSelf: 'center',
    paddingHorizontal: 24,
    paddingTop: 28,
    paddingBottom: 20,
    gap: 20,
  },
});
