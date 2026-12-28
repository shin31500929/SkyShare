// 同じ空の下マップ：最近1週間に投稿された空を地図で見る
import { router } from 'expo-router';
import { useCallback, useMemo, useRef, useState } from 'react';
import { ActivityIndicator, Image, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView, useSafeAreaInsets } from 'react-native-safe-area-context';

import { useAuth } from '../features/auth/AuthProvider';
import { SignedInOnly } from '../features/auth/SignedInOnly';
import { SkyMap } from '../features/map/components/SkyMap';
import { listMapPosts, toPins, type MapBounds } from '../features/map/mapApi';
import { toPostErrorMessage } from '../features/posts/postsApi';
import { TIME_SLOT_LABELS } from '../features/posts/skyLabels';
import type { Post } from '../features/posts/types';
import { ScreenHeader } from '../shared/components/ScreenHeader';
import { colors } from '../shared/theme/colors';
import { formatPostTime } from '../shared/utils/formatTime';

export default function MapScreen() {
  return (
    <SignedInOnly>
      <SkyMapView />
    </SignedInOnly>
  );
}

function SkyMapView() {
  const { authorizedRequest } = useAuth();
  const insets = useSafeAreaInsets();
  const [posts, setPosts] = useState<Post[] | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedKey, setSelectedKey] = useState<string | null>(null);
  const latestRequest = useRef(0);

  // 地図を動かすたびに、その範囲の投稿を読み込む（古い応答が後から届いても使わない）
  const load = useCallback(
    async (bounds: MapBounds) => {
      const request = ++latestRequest.current;
      setLoading(true);
      try {
        const found = await listMapPosts(authorizedRequest, bounds);
        if (request !== latestRequest.current) return;
        setPosts(found);
        setError(null);
      } catch (err) {
        if (request !== latestRequest.current) return;
        setError(toPostErrorMessage(err, '地図の投稿を読み込めませんでした'));
      }
      setLoading(false);
    },
    [authorizedRequest],
  );

  const pins = useMemo(() => toPins(posts ?? []), [posts]);
  const selected = pins.find((pin) => pin.key === selectedKey);
  const message = error ?? (posts?.length === 0 && !loading ? 'この範囲には、最近1週間の投稿がありません' : null);

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader title="同じ空の下" right={loading ? <ActivityIndicator color={colors.subText} /> : null} />
      <View style={styles.flex}>
        <SkyMap pins={pins} selectedKey={selectedKey} onSelect={setSelectedKey} onBoundsChange={load} />

        <View style={[styles.bottom, { paddingBottom: Math.max(insets.bottom, 16) }]} pointerEvents="box-none">
          {selected ? (
            <ScrollView
              key={selected.key}
              horizontal
              showsHorizontalScrollIndicator={false}
              style={styles.cardList}
              contentContainerStyle={styles.cards}
            >
              {selected.posts.map((post) => (
                <PostSummary key={post.id} post={post} />
              ))}
            </ScrollView>
          ) : message ? (
            <Text style={[styles.message, error ? styles.errorMessage : null]} accessibilityRole={error ? 'alert' : undefined}>
              {message}
            </Text>
          ) : null}
        </View>
      </View>
    </SafeAreaView>
  );
}

function PostSummary({ post }: { post: Post }) {
  const name = post.author.display_name || post.author.username;
  const slot = post.time_slot ? `${TIME_SLOT_LABELS[post.time_slot].label}の空` : '空';
  return (
    <Pressable
      accessibilityRole="link"
      accessibilityLabel={`${name}さんのプロフィール`}
      onPress={() => router.push(`/users/${post.author.id}`)}
      style={({ pressed }) => [styles.card, pressed && styles.pressed]}
    >
      <Image source={{ uri: post.image_url }} style={styles.thumbnail} resizeMode="cover" />
      <View style={styles.cardText}>
        <Text style={styles.name} numberOfLines={1}>
          {name}
        </Text>
        <Text style={styles.meta} numberOfLines={1}>
          {slot} · {formatPostTime(post.created_at)}
        </Text>
        {post.caption ? (
          <Text style={styles.caption} numberOfLines={2}>
            {post.caption}
          </Text>
        ) : null}
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  flex: {
    flex: 1,
  },
  bottom: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    alignItems: 'center',
  },
  cardList: {
    alignSelf: 'stretch',
  },
  cards: {
    flexGrow: 1,
    justifyContent: 'center',
    gap: 10,
    paddingVertical: 8,
    paddingHorizontal: 16,
  },
  card: {
    flexDirection: 'row',
    gap: 14,
    width: 310,
    padding: 10,
    borderRadius: 18,
    backgroundColor: colors.surface,
    boxShadow: '0 4px 16px rgba(6, 10, 24, 0.18)',
  },
  pressed: {
    opacity: 0.85,
  },
  thumbnail: {
    width: 84,
    height: 105,
    borderRadius: 10,
    backgroundColor: colors.fill,
  },
  cardText: {
    flex: 1,
    justifyContent: 'center',
    gap: 4,
  },
  name: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.text,
  },
  caption: {
    fontSize: 13,
    lineHeight: 18,
    color: colors.text,
  },
  meta: {
    fontSize: 12,
    color: colors.subText,
  },
  message: {
    marginHorizontal: 16,
    paddingHorizontal: 18,
    paddingVertical: 12,
    borderRadius: 14,
    overflow: 'hidden',
    fontSize: 14,
    color: colors.text,
    backgroundColor: colors.surface,
  },
  errorMessage: {
    color: colors.error,
    backgroundColor: colors.errorBackground,
  },
});
