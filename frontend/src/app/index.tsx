// ログイン後のトップ画面：みんなの空 / フォロー中の空（新着投稿のタイムライン）
import { Redirect, router, useFocusEffect } from 'expo-router';
import { useCallback, useMemo, useState } from 'react';
import { ActivityIndicator, FlatList, Pressable, RefreshControl, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { isTemporaryUsername } from '../features/profile/profileApi';
import { PostCard } from '../features/posts/components/PostCard';
import type { PostSource } from '../features/posts/postsApi';
import { useTimeline } from '../features/posts/useTimeline';
import { MemoryCard } from '../features/skyDays/components/MemoryCard';
import { Avatar } from '../shared/components/Avatar';
import { CenteredMessage } from '../shared/components/CenteredMessage';
import { Icon } from '../shared/components/Icon';
import { colors } from '../shared/theme/colors';

export default function HomeScreen() {
  const { state } = useAuth();

  if (state.status === 'loading') {
    return <CenteredMessage />;
  }
  if (state.status === 'signedOut') {
    return <Redirect href="/login" />;
  }
  return <Timeline />;
}

type Feed = 'all' | 'following';

const FEED_TABS: { feed: Feed; label: string }[] = [
  { feed: 'all', label: 'みんな' },
  { feed: 'following', label: 'フォロー中' },
];

function Timeline() {
  const { state } = useAuth();
  const insets = useSafeAreaInsets();
  const [feed, setFeed] = useState<Feed>('all');
  const source = useMemo<PostSource>(() => ({ kind: feed }), [feed]);
  const timeline = useTimeline(source);
  const { refresh } = timeline;

  // 画面に戻ってくるたびに（投稿した後など）最新を読み込む
  useFocusEffect(
    useCallback(() => {
      refresh();
    }, [refresh]),
  );

  if (state.status !== 'signedIn') return null;
  const { user, isNewUser } = state;

  const header = (
    <View style={styles.listHeader}>
      {isNewUser || isTemporaryUsername(user.username) ? (
        <View style={styles.notice}>
          <Text style={styles.noticeTitle}>{isNewUser ? 'ようこそ SkyShare へ！' : 'プロフィールを設定しましょう'}</Text>
          <Text style={styles.noticeText}>
            ユーザー名（@{user.username}）は仮のものです。好きな名前に変えておきましょう。
          </Text>
          <Pressable
            accessibilityRole="link"
            onPress={() => router.push('/settings/profile')}
            style={({ pressed }) => [styles.noticeButton, pressed && styles.pressed]}
          >
            <Text style={styles.noticeButtonText}>プロフィールを設定する</Text>
          </Pressable>
        </View>
      ) : null}
      <MemoryCard userId={user.id} />
      {timeline.error ? (
        <View style={styles.errorBox} accessibilityRole="alert">
          <Text style={styles.errorText}>{timeline.error}</Text>
        </View>
      ) : null}
    </View>
  );

  const empty = timeline.loaded ? (
    <View style={styles.empty}>
      <Text style={styles.emptyText}>
        {feed === 'following'
          ? 'フォロー中の人の投稿がここに並びます。\n「みんな」や検索から気になる人をフォローしてみましょう。'
          : 'まだ投稿がありません。\n今日の空を最初にシェアしてみましょう。'}
      </Text>
      {feed === 'following' ? (
        <Pressable
          accessibilityRole="link"
          onPress={() => router.push('/search')}
          style={({ pressed }) => [styles.noticeButton, styles.emptyButton, pressed && styles.pressed]}
        >
          <Text style={styles.noticeButtonText}>ユーザーを探す</Text>
        </Pressable>
      ) : null}
    </View>
  ) : (
    <ActivityIndicator color={colors.subText} style={styles.loading} />
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <View style={styles.topBar}>
        <Text style={styles.logo}>SkyShare</Text>
        <View style={styles.topBarActions}>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel="同じ空の下マップ"
            onPress={() => router.push('/map')}
            style={styles.iconButton}
          >
            <Icon name="map" />
          </Pressable>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel="ユーザーを探す"
            onPress={() => router.push('/search')}
            style={styles.iconButton}
          >
            <Icon name="search" />
          </Pressable>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel="マイページ"
            onPress={() => router.push(`/users/${user.id}`)}
            style={({ pressed }) => [styles.iconButton, pressed && styles.pressed]}
          >
            <Avatar name={user.display_name || user.username} size={32} />
          </Pressable>
        </View>
      </View>

      <View style={styles.tabs} accessibilityRole="tablist">
        {FEED_TABS.map((tab) => {
          const selected = tab.feed === feed;
          return (
            <Pressable
              key={tab.feed}
              accessibilityRole="tab"
              accessibilityState={{ selected }}
              onPress={() => setFeed(tab.feed)}
              style={styles.tab}
            >
              <Text style={[styles.tabText, selected && styles.tabTextSelected]}>{tab.label}</Text>
            </Pressable>
          );
        })}
      </View>

      <FlatList
        data={timeline.posts}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => <PostCard post={item} onDelete={timeline.remove} />}
        ListHeaderComponent={header}
        ListEmptyComponent={empty}
        ListFooterComponent={
          timeline.loadingMore ? <ActivityIndicator color={colors.subText} style={styles.loading} /> : undefined
        }
        onEndReached={timeline.hasMore ? timeline.loadMore : undefined}
        onEndReachedThreshold={0.5}
        refreshControl={<RefreshControl refreshing={timeline.refreshing && timeline.loaded} onRefresh={refresh} />}
        contentContainerStyle={styles.list}
        ItemSeparatorComponent={() => <View style={styles.separator} />}
      />

      <Pressable
        accessibilityRole="button"
        onPress={() => router.push('/post/new')}
        style={({ pressed }) => [styles.postButton, { bottom: Math.max(insets.bottom, 20) }, pressed && styles.postPressed]}
      >
        <Icon name="plus" color={colors.onPrimary} />
        <Text style={styles.postButtonText}>空を投稿</Text>
      </Pressable>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  topBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingLeft: 20,
    paddingRight: 10,
    minHeight: 52,
  },
  logo: {
    fontSize: 17,
    fontWeight: '700',
    letterSpacing: -0.4,
    color: colors.text,
  },
  topBarActions: {
    flexDirection: 'row',
    alignItems: 'center',
  },
  tabs: {
    flexDirection: 'row',
    gap: 20,
    paddingHorizontal: 20,
    paddingBottom: 10,
  },
  tab: {
    minHeight: 44,
    justifyContent: 'center',
  },
  tabText: {
    fontSize: 26,
    fontWeight: '700',
    letterSpacing: -0.5,
    color: '#8A919C',
  },
  tabTextSelected: {
    color: colors.text,
  },
  postButton: {
    position: 'absolute',
    alignSelf: 'center',
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    height: 52,
    paddingLeft: 20,
    paddingRight: 24,
    borderRadius: 26,
    backgroundColor: colors.primary,
  },
  postButtonText: {
    color: colors.onPrimary,
    fontWeight: '600',
    fontSize: 16,
  },
  pressed: {
    opacity: 0.8,
  },
  list: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    paddingBottom: 128,
  },
  listHeader: {
    gap: 12,
    paddingHorizontal: 20,
  },
  notice: {
    backgroundColor: colors.fill,
    borderRadius: 16,
    padding: 16,
    gap: 4,
    marginBottom: 16,
  },
  noticeTitle: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  noticeText: {
    fontSize: 14,
    lineHeight: 21,
    color: colors.subText,
  },
  noticeButton: {
    alignSelf: 'flex-start',
    marginTop: 8,
    backgroundColor: colors.primary,
    borderRadius: 999,
    paddingHorizontal: 18,
    paddingVertical: 11,
  },
  emptyButton: {
    alignSelf: 'center',
    marginTop: 12,
  },
  noticeButtonText: {
    color: '#FFFFFF',
    fontSize: 13,
    fontWeight: '700',
  },
  errorBox: {
    backgroundColor: colors.errorBackground,
    borderRadius: 12,
    padding: 12,
    marginBottom: 16,
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
  separator: {
    height: 36,
  },
  empty: {
    alignItems: 'center',
    paddingVertical: 96,
    paddingHorizontal: 24,
    gap: 12,
  },
  emptyText: {
    textAlign: 'center',
    color: colors.subText,
    fontSize: 15,
    lineHeight: 22,
  },
  loading: {
    marginVertical: 24,
  },
  iconButton: {
    width: 44,
    height: 44,
    alignItems: 'center',
    justifyContent: 'center',
  },
  postPressed: {
    backgroundColor: '#343B47',
  },
});
