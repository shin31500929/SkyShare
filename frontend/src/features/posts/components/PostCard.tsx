import { router } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, Image, Pressable, StyleSheet, Text, View } from 'react-native';

import { Avatar } from '../../../shared/components/Avatar';
import { colors } from '../../../shared/theme/colors';
import { formatPostTime } from '../../../shared/utils/formatTime';
import { formatClock, TIME_SLOT_LABELS, weatherLabel } from '../skyLabels';
import type { Post } from '../types';
import { ReactionBar } from './ReactionBar';

interface Props {
  post: Post;
  /** 自分の投稿の削除。失敗したらエラーメッセージを返す */
  onDelete?: (id: string) => Promise<string | null>;
  /** 投稿者の名前をタップしたらプロフィールへ移動する（プロフィール画面の中では false） */
  linkToAuthor?: boolean;
}

export function PostCard({ post, onDelete, linkToAuthor = true }: Props) {
  // 削除は「削除」→「削除する」の2段階で確認する（Webでも同じ動きにするため Alert は使わない）
  const [confirming, setConfirming] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const name = post.author.display_name || post.author.username;

  const handleDelete = async () => {
    if (!onDelete) return;
    setDeleting(true);
    setError(null);
    const message = await onDelete(post.id);
    // 成功したらカードごと消えるので、失敗時だけ状態を戻す
    if (message) {
      setError(message);
      setDeleting(false);
      setConfirming(false);
    }
  };

  return (
    <View style={styles.card}>
      <View>
        <Image
          source={{ uri: post.image_url }}
          style={styles.image}
          resizeMode="cover"
          accessibilityLabel={post.caption ? `空の写真：${post.caption}` : `${name}さんの空の写真`}
        />
        <SkyOverlay post={post} />
      </View>

      <Pressable
        accessibilityRole={linkToAuthor ? 'link' : undefined}
        accessibilityLabel={linkToAuthor ? `${name}さんのプロフィール` : undefined}
        disabled={!linkToAuthor}
        onPress={() => router.push(`/users/${post.author.id}`)}
        style={({ pressed }) => [styles.header, pressed && styles.pressed]}
      >
        <Avatar name={name} size={34} />
        <View style={styles.headerText}>
          <Text style={styles.name} numberOfLines={1}>
            {name}
          </Text>
          <Text style={styles.meta} numberOfLines={1}>
            @{post.author.username} · {formatPostTime(post.created_at)}
          </Text>
        </View>
      </Pressable>

      {post.caption ? <Text style={styles.caption}>{post.caption}</Text> : null}

      <ReactionBar post={post} />

      {post.is_mine && onDelete ? (
        <View style={styles.actions}>
          {post.location ? <Text style={styles.meta}>{ownLocationNote(post)}</Text> : <View />}
          {deleting ? (
            <ActivityIndicator color={colors.error} />
          ) : confirming ? (
            <View style={styles.confirmRow}>
              <Pressable accessibilityRole="button" onPress={() => setConfirming(false)} style={styles.textButton}>
                <Text style={styles.cancelText}>キャンセル</Text>
              </Pressable>
              <Pressable accessibilityRole="button" onPress={handleDelete} style={styles.textButton}>
                <Text style={styles.deleteText}>削除する</Text>
              </Pressable>
            </View>
          ) : (
            <Pressable accessibilityRole="button" onPress={() => setConfirming(true)} style={styles.textButton}>
              <Text style={styles.deleteText}>削除</Text>
            </Pressable>
          )}
        </View>
      ) : null}

      {error ? <Text style={styles.error}>{error}</Text> : null}
    </View>
  );
}

/** 自分の投稿に、位置がほかの人にどう見えているかを添える */
function ownLocationNote(post: Post): string {
  if (!post.map_location) return '位置情報つき（あなたにだけ表示）';
  return post.map_location.approximate ? '地図に公開中（約1kmぼかし）' : '地図に公開中（正確な位置）';
}

/** 写真の下端に重ねる、撮影時刻・時間帯・天気 */
function SkyOverlay({ post }: { post: Post }) {
  const slot = post.time_slot ? TIME_SLOT_LABELS[post.time_slot] : null;
  const weather = post.weather ? weatherLabel(post.weather.code) : null;
  // 早朝なら日の出、夕方なら日の入りの時刻を添える
  const sunTime =
    post.time_slot === 'morning' && post.sunrise_at
      ? `日の出 ${formatClock(post.sunrise_at, post.time_zone)}`
      : post.time_slot === 'evening' && post.sunset_at
        ? `日の入り ${formatClock(post.sunset_at, post.time_zone)}`
        : null;

  return (
    <View style={styles.overlay} pointerEvents="none">
      <View>
        <Text style={styles.clock}>{formatClock(post.captured_at, post.time_zone)}</Text>
        {slot ? <Text style={styles.overlayText}>{sunTime ? `${slot.label}・${sunTime}` : slot.label}</Text> : null}
      </View>
      {weather && post.weather ? (
        <View style={styles.weather}>
          <Text style={styles.temperature}>{post.weather.temperature_c.toFixed(1)}℃</Text>
          <Text style={styles.overlayText}>{weather.label}</Text>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    backgroundColor: colors.surface,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    paddingHorizontal: 20,
    paddingTop: 14,
  },
  pressed: {
    opacity: 0.7,
  },
  headerText: {
    flex: 1,
  },
  name: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.text,
  },
  meta: {
    fontSize: 12,
    color: colors.subText,
  },
  image: {
    width: '100%',
    aspectRatio: 4 / 5,
    backgroundColor: colors.fill,
  },
  caption: {
    paddingHorizontal: 20,
    paddingTop: 10,
    fontSize: 15,
    lineHeight: 24,
    color: colors.text,
  },
  actions: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingLeft: 20,
    paddingRight: 12,
  },
  confirmRow: {
    flexDirection: 'row',
    gap: 4,
  },
  textButton: {
    minHeight: 44,
    justifyContent: 'center',
    paddingHorizontal: 8,
  },
  deleteText: {
    color: colors.error,
    fontWeight: '600',
    fontSize: 14,
  },
  cancelText: {
    color: colors.subText,
    fontSize: 14,
  },
  error: {
    color: colors.error,
    fontSize: 13,
    paddingHorizontal: 20,
    paddingTop: 4,
  },
  overlay: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    flexDirection: 'row',
    alignItems: 'flex-end',
    justifyContent: 'space-between',
    paddingHorizontal: 20,
    paddingTop: 80,
    paddingBottom: 18,
    backgroundImage: 'linear-gradient(to bottom, rgba(6, 10, 24, 0), rgba(6, 10, 24, 0.55) 50%, rgba(6, 10, 24, 0.78))',
  },
  clock: {
    fontSize: 52,
    lineHeight: 58,
    fontWeight: '200',
    letterSpacing: -1.5,
    marginLeft: -4, // 細い数字の余白ぶん、下の文字と左端を揃える
    fontVariant: ['tabular-nums'],
    color: '#FFFFFF',
  },
  overlayText: {
    fontSize: 13,
    lineHeight: 18,
    fontWeight: '500',
    color: '#FFFFFF',
  },
  weather: {
    alignItems: 'flex-end',
  },
  temperature: {
    fontSize: 20,
    lineHeight: 28,
    fontWeight: '300',
    color: '#FFFFFF',
  },
});
