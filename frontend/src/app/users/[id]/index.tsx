// ユーザーのプロフィール画面：フォロー数・フォローボタン・そのユーザーの投稿
import { Link, useFocusEffect, useLocalSearchParams } from 'expo-router';
import { useCallback, useMemo, useState } from 'react';
import { ActivityIndicator, FlatList, Pressable, RefreshControl, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../../../features/auth/AuthProvider';
import { SignedInOnly } from '../../../features/auth/SignedInOnly';
import { FollowButton } from '../../../features/follows/components/FollowButton';
import { follow, getProfile, toFollowErrorMessage, unfollow } from '../../../features/follows/followsApi';
import type { UserProfile } from '../../../features/follows/types';
import { PostCard } from '../../../features/posts/components/PostCard';
import type { PostSource } from '../../../features/posts/postsApi';
import { useTimeline } from '../../../features/posts/useTimeline';
import { DayGrid } from '../../../features/skyDays/components/DayGrid';
import { listSkyDays, skyToday, toDateString, type SkySlot } from '../../../features/skyDays/skyDaysApi';
import { Avatar } from '../../../shared/components/Avatar';
import { ScreenHeader } from '../../../shared/components/ScreenHeader';
import { colors } from '../../../shared/theme/colors';

export default function UserProfileScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  return (
    <SignedInOnly>
      <Profile key={id} userId={id} />
    </SignedInOnly>
  );
}

function Profile({ userId }: { userId: string }) {
  const { state, authorizedRequest, signOut } = useAuth();
  // プロフィールを読み込めなくてもログアウトできるように、ログイン情報で判定する
  const isMe = state.status === 'signedIn' && state.user.id === userId;
  const [profile, setProfile] = useState<UserProfile | null>(null);
  const [profileError, setProfileError] = useState<string | null>(null);
  const [today, setToday] = useState<SkySlot[]>([]);
  const [followBusy, setFollowBusy] = useState(false);
  const [followError, setFollowError] = useState<string | null>(null);

  const source = useMemo<PostSource>(() => ({ kind: 'user', userId }), [userId]);
  const posts = useTimeline(source);
  const refreshPosts = posts.refresh;

  const loadProfile = useCallback(async () => {
    setProfileError(null);
    try {
      setProfile(await getProfile(authorizedRequest, userId));
    } catch (err) {
      setProfileError(toFollowErrorMessage(err, 'プロフィールを読み込めませんでした'));
    }
  }, [authorizedRequest, userId]);

  // 今日の4枠。読み込めなくても、プロフィールと投稿は表示する
  const loadToday = useCallback(async () => {
    const date = toDateString(skyToday());
    try {
      const days = await listSkyDays(authorizedRequest, userId, date, date);
      setToday(days[0]?.slots ?? []);
    } catch (err) {
      console.warn('今日の空を読み込めませんでした', err);
    }
  }, [authorizedRequest, userId]);

  const refreshAll = useCallback(() => {
    loadProfile();
    loadToday();
    refreshPosts();
  }, [loadProfile, loadToday, refreshPosts]);

  const removePost = async (id: string) => {
    const message = await posts.remove(id);
    if (!message) loadToday();
    return message;
  };

  // 画面に戻ってくるたびに（一覧でフォローを変えた後など）最新を読み込む
  useFocusEffect(
    useCallback(() => {
      refreshAll();
    }, [refreshAll]),
  );

  const toggleFollow = async () => {
    if (!profile) return;
    setFollowBusy(true);
    setFollowError(null);
    try {
      const updated = profile.is_following
        ? await unfollow(authorizedRequest, profile.id)
        : await follow(authorizedRequest, profile.id);
      setProfile(updated);
    } catch (err) {
      setFollowError(toFollowErrorMessage(err, 'フォローを変更できませんでした'));
    } finally {
      setFollowBusy(false);
    }
  };

  const title = profile ? profile.display_name || profile.username : 'プロフィール';

  const header = (
    <View style={styles.headerArea}>
      {profile ? (
        <View style={styles.card}>
          <View style={styles.topRow}>
            <Avatar name={profile.display_name || profile.username} size={76} />
            <View style={styles.action}>
              {profile.is_me ? (
                <View style={styles.myActions}>
                  <Link href="/settings/notifications" asChild>
                    <Pressable accessibilityRole="link" style={styles.editButton}>
                      <Text style={styles.editButtonText}>通知</Text>
                    </Pressable>
                  </Link>
                  <Link href="/settings/profile" asChild>
                    <Pressable accessibilityRole="link" style={styles.editButton}>
                      <Text style={styles.editButtonText}>プロフィールを編集</Text>
                    </Pressable>
                  </Link>
                </View>
              ) : (
                <FollowButton isFollowing={profile.is_following} busy={followBusy} onPress={toggleFollow} />
              )}
            </View>
          </View>

          <View style={styles.names}>
            <Text style={styles.displayName}>{profile.display_name || profile.username}</Text>
            <View style={styles.usernameRow}>
              <Text style={styles.username}>@{profile.username}</Text>
              {profile.is_followed_by ? <Text style={styles.badge}>フォローされています</Text> : null}
              {profile.is_me ? <Text style={styles.badge}>あなた</Text> : null}
            </View>
          </View>

          {profile.bio ? <Text style={styles.bio}>{profile.bio}</Text> : null}

          <View style={styles.counts}>
            <Link href={`/users/${profile.id}/following`} asChild>
              <Pressable accessibilityRole="link" style={styles.countLink}>
                <Text style={styles.countNumber}>{profile.following_count}</Text>
                <Text style={styles.countLabel}>フォロー中</Text>
              </Pressable>
            </Link>
            <Link href={`/users/${profile.id}/followers`} asChild>
              <Pressable accessibilityRole="link" style={styles.countLink}>
                <Text style={styles.countNumber}>{profile.follower_count}</Text>
                <Text style={styles.countLabel}>フォロワー</Text>
              </Pressable>
            </Link>
          </View>

          {followError ? <Text style={styles.inlineError}>{followError}</Text> : null}
        </View>
      ) : profileError ? null : (
        <ActivityIndicator color={colors.subText} style={styles.loading} />
      )}

      {profileError || posts.error ? (
        <View style={styles.errorBox} accessibilityRole="alert">
          <Text style={styles.errorText}>{profileError ?? posts.error}</Text>
        </View>
      ) : null}

      {profile ? (
        <View style={styles.today}>
          <View style={styles.todayHeader}>
            <Text style={styles.sectionTitle}>今日の空</Text>
            <Link href={`/users/${profile.id}/calendar`} asChild>
              <Pressable accessibilityRole="link" style={styles.editButton}>
                <Text style={styles.editButtonText}>空カレンダー</Text>
              </Pressable>
            </Link>
          </View>
          {today.length > 0 || profile.is_me ? (
            <DayGrid slots={today} />
          ) : (
            <Text style={styles.todayEmpty}>今日の空はまだありません。</Text>
          )}
        </View>
      ) : null}

      {profile ? <Text style={styles.sectionTitle}>投稿</Text> : null}
    </View>
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader
        title={title}
        right={
          isMe ? (
            <Pressable accessibilityRole="button" onPress={signOut} style={styles.signOut}>
              <Text style={styles.signOutText}>ログアウト</Text>
            </Pressable>
          ) : undefined
        }
      />
      <FlatList
        data={profile ? posts.posts : []}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => <PostCard post={item} onDelete={removePost} linkToAuthor={false} />}
        ListHeaderComponent={header}
        ListEmptyComponent={
          profile && posts.loaded ? (
            <Text style={styles.empty}>まだ投稿がありません。</Text>
          ) : profile ? (
            <ActivityIndicator color={colors.subText} style={styles.loading} />
          ) : undefined
        }
        ListFooterComponent={
          posts.loadingMore ? <ActivityIndicator color={colors.subText} style={styles.loading} /> : undefined
        }
        onEndReached={posts.hasMore ? posts.loadMore : undefined}
        onEndReachedThreshold={0.5}
        refreshControl={<RefreshControl refreshing={posts.refreshing && posts.loaded} onRefresh={refreshAll} />}
        contentContainerStyle={styles.list}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
      />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  list: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    paddingBottom: 64,
  },
  headerArea: {
    gap: 24,
    paddingHorizontal: 20,
    paddingTop: 12,
    paddingBottom: 16,
  },
  card: {
    gap: 14,
  },
  topRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  action: {
    alignItems: 'flex-end',
  },
  myActions: {
    flexDirection: 'row',
    gap: 8,
  },
  editButton: {
    minHeight: 44,
    justifyContent: 'center',
    borderRadius: 22,
    paddingHorizontal: 16,
    backgroundColor: colors.fill,
  },
  editButtonText: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.text,
  },
  names: {
    gap: 2,
  },
  displayName: {
    fontSize: 28,
    fontWeight: '700',
    letterSpacing: -0.5,
    color: colors.text,
  },
  usernameRow: {
    flexDirection: 'row',
    alignItems: 'center',
    flexWrap: 'wrap',
    gap: 8,
  },
  username: {
    fontSize: 14,
    color: colors.subText,
  },
  badge: {
    fontSize: 12,
    color: colors.subText,
    backgroundColor: colors.fill,
    borderRadius: 6,
    paddingHorizontal: 8,
    paddingVertical: 3,
    overflow: 'hidden',
  },
  bio: {
    fontSize: 15,
    lineHeight: 22,
    color: colors.text,
  },
  counts: {
    flexDirection: 'row',
    gap: 20,
  },
  countLink: {
    flexDirection: 'row',
    alignItems: 'baseline',
    gap: 5,
    paddingVertical: 10,
  },
  countNumber: {
    fontSize: 20,
    fontWeight: '600',
    color: colors.text,
  },
  countLabel: {
    fontSize: 14,
    color: colors.subText,
  },
  inlineError: {
    color: colors.error,
    fontSize: 13,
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
  sectionTitle: {
    fontSize: 17,
    fontWeight: '600',
    color: colors.text,
  },
  today: {
    gap: 12,
  },
  todayHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  todayEmpty: {
    fontSize: 14,
    color: colors.subText,
  },
  separator: {
    height: 36,
  },
  empty: {
    textAlign: 'center',
    color: colors.subText,
    fontSize: 15,
    paddingVertical: 48,
  },
  loading: {
    marginVertical: 24,
  },
  signOut: {
    minHeight: 44,
    justifyContent: 'center',
  },
  signOutText: {
    fontSize: 14,
    color: colors.subText,
  },
});
