// ログイン後のトップ画面（今はログイン確認用の仮画面）
import { Redirect } from 'expo-router';
import { Pressable, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { CenteredMessage } from '../shared/components/CenteredMessage';
import { colors } from '../shared/theme/colors';

export default function HomeScreen() {
  const { state, signOut } = useAuth();

  if (state.status === 'loading') {
    return <CenteredMessage />;
  }
  if (state.status === 'signedOut') {
    return <Redirect href="/login" />;
  }

  const { user, isNewUser } = state;

  return (
    <SafeAreaView style={styles.safeArea}>
      <View style={styles.container}>
        <Text style={styles.title}>{isNewUser ? 'ようこそ SkyShare へ！' : 'おかえりなさい'}</Text>

        <View style={styles.card}>
          <Text style={styles.name}>{user.display_name || user.username}</Text>
          <Text style={styles.username}>@{user.username}</Text>
          {isNewUser ? (
            <Text style={styles.hint}>ユーザー名は仮のものです。プロフィール編集は今後追加します。</Text>
          ) : null}
        </View>

        <Pressable
          accessibilityRole="button"
          onPress={signOut}
          style={({ pressed }) => [styles.logout, pressed && styles.pressed]}
        >
          <Text style={styles.logoutText}>ログアウト</Text>
        </Pressable>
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
    padding: 24,
    justifyContent: 'center',
    gap: 24,
  },
  title: {
    fontSize: 24,
    fontWeight: '700',
    color: colors.text,
    textAlign: 'center',
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: 16,
    padding: 20,
    gap: 4,
    borderWidth: 1,
    borderColor: colors.border,
  },
  name: {
    fontSize: 20,
    fontWeight: '700',
    color: colors.text,
  },
  username: {
    fontSize: 14,
    color: colors.subText,
  },
  hint: {
    marginTop: 8,
    fontSize: 12,
    color: colors.subText,
  },
  logout: {
    height: 48,
    borderRadius: 24,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 1,
    borderColor: colors.border,
    backgroundColor: colors.surface,
  },
  pressed: {
    opacity: 0.8,
  },
  logoutText: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.error,
  },
});
