import { router } from 'expo-router';
import { useState } from 'react';
import { ActivityIndicator, Image, Pressable, StyleSheet, Text, View } from 'react-native';

import { Avatar } from '../../../shared/components/Avatar';
import { colors } from '../../../shared/theme/colors';
import { formatPostTime } from '../../../shared/utils/formatTime';
import { formatClock, TIME_SLOT_LABELS, weatherLabel } from '../skyLabels';
import type { Post } from '../types';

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
      <Pressable
        accessibilityRole={linkToAuthor ? 'link' : undefined}
        accessibilityLabel={linkToAuthor ? `${name}さんのプロフィール` : undefined}
        disabled={!linkToAuthor}
        onPress={() => router.push(`/users/${post.author.id}`)}
        style={({ pressed }) => [styles.header, pressed && styles.pressed]}
      >
        <Avatar name={name} />
        <View style={styles.headerText}>
          <Text style={styles.name} numberOfLines={1}>
            {name}
          </Text>
          <Text style={styles.meta} numberOfLines={1}>
            @{post.author.username} · {formatPostTime(post.created_at)}
          </Text>
        </View>
      </Pressable>

      <Image
        source={{ uri: post.image_url }}
        style={styles.image}
        resizeMode="cover"
        accessibilityLabel={post.caption ? `空の写真：${post.caption}` : `${name}さんの空の写真`}
      />

      <SkyTags post={post} />

      {post.caption ? <Text style={styles.caption}>{post.caption}</Text> : null}

      {post.is_mine && onDelete ? (
        <View style={styles.actions}>
          {post.location ? <Text style={styles.meta}>📍 位置情報つき（あなたにだけ表示）</Text> : <View />}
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

/** 時間帯・天気・日の出/日の入りのタグ */
function SkyTags({ post }: { post: Post }) {
  const slot = post.time_slot ? TIME_SLOT_LABELS[post.time_slot] : null;
  const weather = post.weather ? weatherLabel(post.weather.code) : null;
  // 早朝なら日の出、夕方なら日の入りの時刻を添える
  const sunTime =
    post.time_slot === 'morning' && post.sunrise_at
      ? `日の出 ${formatClock(post.sunrise_at, post.time_zone)}`
      : post.time_slot === 'evening' && post.sunset_at
        ? `日の入り ${formatClock(post.sunset_at, post.time_zone)}`
        : null;

  if (!slot && !weather) return null;
  return (
    <View style={styles.tags}>
      {slot ? (
        <Text style={[styles.tag, styles.slotTag]}>
          {slot.emoji} {slot.label}
          {sunTime ? `・${sunTime}` : ''}
        </Text>
      ) : null}
      {weather && post.weather ? (
        <Text style={styles.tag}>
          {weather.emoji} {weather.label} {post.weather.temperature_c.toFixed(1)}℃
        </Text>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  tags: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 6,
    paddingHorizontal: 12,
    paddingTop: 10,
  },
  tag: {
    fontSize: 12,
    color: colors.text,
    backgroundColor: colors.background,
    borderRadius: 999,
    paddingHorizontal: 10,
    paddingVertical: 4,
    overflow: 'hidden',
  },
  slotTag: {
    fontWeight: '700',
  },
  card: {
    backgroundColor: colors.surface,
    borderRadius: 16,
    borderWidth: 1,
    borderColor: colors.border,
    overflow: 'hidden',
    paddingBottom: 12,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    padding: 12,
  },
  pressed: {
    opacity: 0.7,
  },
  headerText: {
    flex: 1,
  },
  name: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  meta: {
    fontSize: 12,
    color: colors.subText,
  },
  image: {
    width: '100%',
    aspectRatio: 4 / 5,
    backgroundColor: colors.border,
  },
  caption: {
    paddingHorizontal: 12,
    paddingTop: 10,
    fontSize: 15,
    lineHeight: 22,
    color: colors.text,
  },
  actions: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    paddingHorizontal: 12,
    paddingTop: 6,
  },
  confirmRow: {
    flexDirection: 'row',
    gap: 4,
  },
  textButton: {
    paddingVertical: 8,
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
    paddingHorizontal: 12,
    paddingTop: 4,
  },
});
