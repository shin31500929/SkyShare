// ログイン後のトップ画面：みんなの空 / フォロー中の空（新着投稿のタイムライン）
import { Redirect, router, useFocusEffect } from 'expo-router';
import { useCallback, useMemo, useState } from 'react';
import { ActivityIndicator, FlatList, Pressable, RefreshControl, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { isTemporaryUsername } from '../features/profile/profileApi';
import { PostCard } from '../features/posts/components/PostCard';
import type { PostSource } from '../features/posts/postsApi';
import { useTimeline } from '../features/posts/useTimeline';
import { CenteredMessage } from '../shared/components/CenteredMessage';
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
  const { state, signOut } = useAuth();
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
      {timeline.error ? (
        <View style={styles.errorBox} accessibilityRole="alert">
          <Text style={styles.errorText}>{timeline.error}</Text>
        </View>
      ) : null}
    </View>
  );

  const empty = timeline.loaded ? (
    <View style={styles.empty}>
      <Text style={styles.emptyEmoji}>🌤️</Text>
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
          <Text style={styles.noticeButtonText}>🔍 ユーザーを探す</Text>
        </Pressable>
      ) : null}
    </View>
  ) : (
    <ActivityIndicator color={colors.sky} style={styles.loading} />
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <View style={styles.topBar}>
        <Text style={styles.logo}>SkyShare</Text>
        <View style={styles.topBarActions}>
          <Pressable
            accessibilityRole="link"
            accessibilityLabel="ユーザーを探す"
            onPress={() => router.push('/search')}
            style={styles.textButton}
          >
            <Text style={styles.searchIcon}>🔍</Text>
          </Pressable>
          <Pressable accessibilityRole="button" onPress={signOut} style={styles.textButton}>
            <Text style={styles.logoutText}>ログアウト</Text>
          </Pressable>
          <Pressable
            accessibilityRole="link"
            onPress={() => router.push(`/users/${user.id}`)}
            style={styles.textButton}
          >
            <Text style={styles.myPageText}>マイページ</Text>
          </Pressable>
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push('/post/new')}
            style={({ pressed }) => [styles.postButton, pressed && styles.pressed]}
          >
            <Text style={styles.postButtonText}>＋ 投稿</Text>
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
              style={[styles.tab, selected && styles.tabSelected]}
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
          timeline.loadingMore ? <ActivityIndicator color={colors.sky} style={styles.loading} /> : undefined
        }
        onEndReached={timeline.hasMore ? timeline.loadMore : undefined}
        onEndReachedThreshold={0.5}
        refreshControl={<RefreshControl refreshing={timeline.refreshing && timeline.loaded} onRefresh={refresh} />}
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
  topBar: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 16,
    paddingVertical: 10,
    borderBottomWidth: 1,
    borderBottomColor: colors.border,
    backgroundColor: colors.surface,
  },
  logo: {
    fontSize: 20,
    fontWeight: '800',
    color: colors.skyDeep,
  },
  topBarActions: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
  },
  textButton: {
    paddingVertical: 8,
    paddingHorizontal: 8,
  },
  logoutText: {
    fontSize: 14,
    color: colors.subText,
  },
  myPageText: {
    fontSize: 14,
    color: colors.skyDeep,
    fontWeight: '600',
  },
  tabs: {
    flexDirection: 'row',
    backgroundColor: colors.surface,
    borderBottomWidth: 1,
    borderBottomColor: colors.border,
  },
  tab: {
    flex: 1,
    alignItems: 'center',
    paddingVertical: 12,
    borderBottomWidth: 3,
    borderBottomColor: 'transparent',
  },
  tabSelected: {
    borderBottomColor: colors.sky,
  },
  tabText: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.subText,
  },
  tabTextSelected: {
    color: colors.skyDeep,
  },
  postButton: {
    height: 36,
    paddingHorizontal: 16,
    borderRadius: 18,
    backgroundColor: colors.sky,
    alignItems: 'center',
    justifyContent: 'center',
  },
  postButtonText: {
    color: '#FFFFFF',
    fontWeight: '700',
    fontSize: 14,
  },
  pressed: {
    opacity: 0.8,
  },
  list: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    padding: 16,
    paddingBottom: 48,
  },
  listHeader: {
    gap: 12,
    marginBottom: 12,
  },
  notice: {
    backgroundColor: colors.surface,
    borderRadius: 12,
    borderWidth: 1,
    borderColor: colors.border,
    padding: 14,
    gap: 4,
  },
  noticeTitle: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  noticeText: {
    fontSize: 13,
    color: colors.subText,
  },
  noticeButton: {
    alignSelf: 'flex-start',
    marginTop: 6,
    backgroundColor: colors.sky,
    borderRadius: 999,
    paddingHorizontal: 14,
    paddingVertical: 8,
  },
  emptyButton: {
    alignSelf: 'center',
    marginTop: 12,
  },
  searchIcon: {
    fontSize: 16,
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
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
  separator: {
    height: 16,
  },
  empty: {
    alignItems: 'center',
    paddingVertical: 64,
    gap: 12,
  },
  emptyEmoji: {
    fontSize: 48,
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
});
