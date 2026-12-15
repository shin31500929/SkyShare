import { ActivityIndicator, Pressable, StyleSheet, Text } from 'react-native';

import { colors } from '../../../shared/theme/colors';

interface Props {
  isFollowing: boolean;
  busy?: boolean;
  onPress: () => void;
  size?: 'small' | 'normal';
}

/** フォローする / フォロー中 の切り替えボタン */
export function FollowButton({ isFollowing, busy = false, onPress, size = 'normal' }: Props) {
  const small = size === 'small';
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected: isFollowing, busy }}
      accessibilityLabel={isFollowing ? 'フォローを解除する' : 'フォローする'}
      onPress={onPress}
      disabled={busy}
      style={({ pressed }) => [
        styles.button,
        small && styles.small,
        isFollowing ? styles.following : styles.notFollowing,
        pressed && styles.pressed,
      ]}
    >
      {busy ? (
        <ActivityIndicator color={isFollowing ? colors.skyDeep : '#FFFFFF'} size="small" />
      ) : (
        <Text style={[styles.text, small && styles.smallText, isFollowing ? styles.followingText : styles.notFollowingText]}>
          {isFollowing ? 'フォロー中' : 'フォローする'}
        </Text>
      )}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: {
    minWidth: 112,
    height: 36,
    paddingHorizontal: 16,
    borderRadius: 18,
    alignItems: 'center',
    justifyContent: 'center',
    borderWidth: 1,
  },
  small: {
    minWidth: 96,
    height: 32,
    paddingHorizontal: 12,
  },
  notFollowing: {
    backgroundColor: colors.sky,
    borderColor: colors.sky,
  },
  following: {
    backgroundColor: colors.surface,
    borderColor: colors.border,
  },
  pressed: {
    opacity: 0.8,
  },
  text: {
    fontSize: 14,
    fontWeight: '700',
  },
  smallText: {
    fontSize: 13,
  },
  notFollowingText: {
    color: '#FFFFFF',
  },
  followingText: {
    color: colors.text,
  },
});
