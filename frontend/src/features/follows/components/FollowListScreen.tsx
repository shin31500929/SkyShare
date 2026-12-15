import { useFocusEffect } from 'expo-router';
import { useCallback } from 'react';
import { ActivityIndicator, FlatList, RefreshControl, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { ScreenHeader } from '../../../shared/components/ScreenHeader';
import { colors } from '../../../shared/theme/colors';
import type { FollowListKind } from '../types';
import { useFollowList } from '../useFollowList';
import { UserRow } from './UserRow';

const TITLES: Record<FollowListKind, string> = {
  followers: 'フォロワー',
  following: 'フォロー中',
};

const EMPTY_TEXT: Record<FollowListKind, string> = {
  followers: 'まだフォロワーはいません。',
  following: 'まだ誰もフォローしていません。',
};

/** フォロワー / フォロー中の一覧画面 */
export function FollowListScreen({ userId, kind }: { userId: string; kind: FollowListKind }) {
  const list = useFollowList(userId, kind);
  const { refresh } = list;

  // 画面に戻ってくるたびに読み直す（プロフィールでフォローを変えた後など）
  useFocusEffect(
    useCallback(() => {
      refresh();
    }, [refresh]),
  );

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader title={TITLES[kind]} />
      <FlatList
        data={list.users}
        keyExtractor={(item) => item.id}
        renderItem={({ item }) => (
          <UserRow user={item} busy={list.pendingIds.has(item.id)} onToggleFollow={list.toggleFollow} />
        )}
        ListHeaderComponent={
          list.error ? (
            <View style={styles.errorBox} accessibilityRole="alert">
              <Text style={styles.errorText}>{list.error}</Text>
            </View>
          ) : undefined
        }
        ListEmptyComponent={
          list.loaded ? (
            <Text style={styles.empty}>{EMPTY_TEXT[kind]}</Text>
          ) : (
            <ActivityIndicator color={colors.sky} style={styles.loading} />
          )
        }
        ListFooterComponent={
          list.loadingMore ? <ActivityIndicator color={colors.sky} style={styles.loading} /> : undefined
        }
        onEndReached={list.hasMore ? list.loadMore : undefined}
        onEndReachedThreshold={0.5}
        refreshControl={<RefreshControl refreshing={list.refreshing && list.loaded} onRefresh={refresh} />}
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
    paddingVertical: 8,
    paddingBottom: 48,
  },
  separator: {
    height: 1,
    backgroundColor: colors.border,
  },
  errorBox: {
    backgroundColor: colors.errorBackground,
    borderRadius: 12,
    padding: 12,
    margin: 16,
  },
  errorText: {
    color: colors.error,
    fontSize: 14,
  },
  empty: {
    textAlign: 'center',
    color: colors.subText,
    fontSize: 15,
    paddingVertical: 64,
  },
  loading: {
    marginVertical: 24,
  },
});
