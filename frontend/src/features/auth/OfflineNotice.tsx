import { useState } from 'react';
import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../shared/theme/colors';
import { useAuth } from './AuthProvider';

/** サーバーにつながらずログインを復元できない間、画面全体に重ねて知らせる（自動でもつなぎ直す） */
export function OfflineNotice() {
  const { state, retryRestore } = useAuth();
  const [retrying, setRetrying] = useState(false);

  if (state.status !== 'loading' || !state.offline) return null;

  const retry = async () => {
    setRetrying(true);
    await retryRestore();
    setRetrying(false);
  };

  return (
    <View style={styles.container} accessibilityRole="alert">
      <Text style={styles.title}>サーバーに接続できません</Text>
      <Text style={styles.text}>ログインはそのまま残っています。{'\n'}つながると自動で再開します。</Text>
      <Pressable
        accessibilityRole="button"
        disabled={retrying}
        onPress={retry}
        style={({ pressed }) => [styles.button, pressed && styles.pressed]}
      >
        {retrying ? (
          <ActivityIndicator color={colors.onPrimary} />
        ) : (
          <Text style={styles.buttonText}>もう一度つなぐ</Text>
        )}
      </Pressable>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    ...StyleSheet.absoluteFill,
    alignItems: 'center',
    justifyContent: 'center',
    gap: 10,
    padding: 32,
    backgroundColor: colors.background,
  },
  title: {
    fontSize: 20,
    fontWeight: '700',
    color: colors.text,
  },
  text: {
    textAlign: 'center',
    fontSize: 14,
    lineHeight: 22,
    color: colors.subText,
  },
  button: {
    minWidth: 168,
    height: 48,
    marginTop: 14,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: 24,
    paddingHorizontal: 24,
    backgroundColor: colors.primary,
  },
  pressed: {
    opacity: 0.8,
  },
  buttonText: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.onPrimary,
  },
});
