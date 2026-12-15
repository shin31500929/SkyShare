// ログイン後のトップ画面：みんなの空（新着投稿のタイムライン）
import { Redirect, router, useFocusEffect } from 'expo-router';
import { useCallback } from 'react';
import { ActivityIndicator, FlatList, Pressable, RefreshControl, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { PostCard } from '../features/posts/components/PostCard';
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

function Timeline() {
  const { state, signOut } = useAuth();
  const timeline = useTimeline();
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
      {isNewUser ? (
        <View style={styles.notice}>
          <Text style={styles.noticeTitle}>ようこそ SkyShare へ！</Text>
          <Text style={styles.noticeText}>
            ユーザー名（@{user.username}）は仮のものです。プロフィール編集は今後追加します。
          </Text>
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
      <Text style={styles.emptyText}>まだ投稿がありません。{'\n'}今日の空を最初にシェアしてみましょう。</Text>
    </View>
  ) : (
    <ActivityIndicator color={colors.sky} style={styles.loading} />
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <View style={styles.topBar}>
        <Text style={styles.logo}>SkyShare</Text>
        <View style={styles.topBarActions}>
          <Pressable accessibilityRole="button" onPress={signOut} style={styles.textButton}>
            <Text style={styles.logoutText}>ログアウト</Text>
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
