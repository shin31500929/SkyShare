import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';

interface Props {
  label: string;
  mark: string;
  variant: 'google' | 'x';
  onPress: () => void;
  disabled?: boolean;
  loading?: boolean;
  note?: string;
}

export function LoginButton({ label, mark, variant, onPress, disabled, loading, note }: Props) {
  const dark = variant === 'x';
  return (
    <View style={styles.wrapper}>
      <Pressable
        accessibilityRole="button"
        accessibilityLabel={label}
        accessibilityState={{ disabled: !!disabled, busy: !!loading }}
        disabled={disabled || loading}
        onPress={onPress}
        style={({ pressed }) => [
          styles.button,
          dark ? styles.dark : styles.light,
          (disabled || loading) && styles.disabled,
          pressed && styles.pressed,
        ]}
      >
        {loading ? (
          <ActivityIndicator color={dark ? '#FFFFFF' : colors.text} />
        ) : (
          <>
            <Text style={[styles.mark, dark ? styles.darkText : styles.googleMark]}>{mark}</Text>
            <Text style={[styles.label, dark ? styles.darkText : styles.lightText]}>{label}</Text>
          </>
        )}
      </Pressable>
      {note ? <Text style={styles.note}>{note}</Text> : null}
    </View>
  );
}

const styles = StyleSheet.create({
  wrapper: {
    gap: 6,
  },
  button: {
    height: 54,
    borderRadius: 27,
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 10,
    paddingHorizontal: 20,
  },
  light: {
    backgroundColor: colors.surface,
    borderWidth: 1,
    borderColor: '#C9CED6',
  },
  dark: {
    backgroundColor: colors.primary,
  },
  disabled: {
    opacity: 0.45,
  },
  pressed: {
    opacity: 0.8,
  },
  mark: {
    fontSize: 20,
    fontWeight: '700',
  },
  googleMark: {
    color: '#4285F4',
  },
  label: {
    fontSize: 16,
    fontWeight: '600',
  },
  lightText: {
    color: colors.text,
  },
  darkText: {
    color: '#FFFFFF',
  },
  note: {
    fontSize: 12,
    color: colors.subText,
    textAlign: 'center',
  },
});
