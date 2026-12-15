import { Redirect } from 'expo-router';
import { StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { LoginButton } from '../features/auth/components/LoginButton';
import { useGoogleLogin, useXLogin } from '../features/auth/useOAuthLogin';
import { colors } from '../shared/theme/colors';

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
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.container}>
        <View style={styles.hero}>
          <Text style={styles.sun}>☀️</Text>
          <Text style={styles.title}>SkyShare</Text>
          <Text style={styles.tagline}>今日の空を、みんなとシェアしよう</Text>
        </View>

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

        <Text style={styles.footer}>はじめての方も、そのままログインするとアカウントが作成されます。</Text>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  container: {
    flex: 1,
    width: '100%',
    maxWidth: 420,
    alignSelf: 'center',
    paddingHorizontal: 24,
    paddingVertical: 32,
    justifyContent: 'center',
    gap: 40,
  },
  hero: {
    alignItems: 'center',
    gap: 8,
  },
  sun: {
    fontSize: 56,
  },
  title: {
    fontSize: 36,
    fontWeight: '800',
    color: colors.skyDeep,
    letterSpacing: 0.5,
  },
  tagline: {
    fontSize: 15,
    color: colors.subText,
  },
  buttons: {
    gap: 14,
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
    fontSize: 12,
    color: colors.subText,
    textAlign: 'center',
  },
});
