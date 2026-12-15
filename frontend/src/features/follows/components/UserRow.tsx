import { router } from 'expo-router';
import { Pressable, StyleSheet, Text, View } from 'react-native';

import { Avatar } from '../../../shared/components/Avatar';
import { colors } from '../../../shared/theme/colors';
import type { FollowUser } from '../types';
import { FollowButton } from './FollowButton';

interface Props {
  user: FollowUser;
  busy: boolean;
  onToggleFollow: (user: FollowUser) => void;
}

/** フォロー・フォロワー一覧の1行（タップでプロフィールへ） */
export function UserRow({ user, busy, onToggleFollow }: Props) {
  const name = user.display_name || user.username;

  return (
    <View style={styles.row}>
      <Pressable
        accessibilityRole="link"
        accessibilityLabel={`${name}さんのプロフィール`}
        onPress={() => router.push(`/users/${user.id}`)}
        style={({ pressed }) => [styles.main, pressed && styles.pressed]}
      >
        <Avatar name={name} size={44} />
        <View style={styles.text}>
          <Text style={styles.name} numberOfLines={1}>
            {name}
          </Text>
          <Text style={styles.username} numberOfLines={1}>
            @{user.username}
          </Text>
          {user.bio ? (
            <Text style={styles.bio} numberOfLines={2}>
              {user.bio}
            </Text>
          ) : null}
        </View>
      </Pressable>
      {user.is_me ? (
        <Text style={styles.me}>あなた</Text>
      ) : (
        <FollowButton size="small" isFollowing={user.is_following} busy={busy} onPress={() => onToggleFollow(user)} />
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
    paddingVertical: 12,
    paddingHorizontal: 16,
    backgroundColor: colors.surface,
  },
  main: {
    flex: 1,
    flexDirection: 'row',
    alignItems: 'center',
    gap: 12,
  },
  pressed: {
    opacity: 0.7,
  },
  text: {
    flex: 1,
    gap: 2,
  },
  name: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  username: {
    fontSize: 13,
    color: colors.subText,
  },
  bio: {
    fontSize: 13,
    color: colors.text,
    marginTop: 2,
  },
  me: {
    fontSize: 13,
    color: colors.subText,
    paddingHorizontal: 8,
  },
});
