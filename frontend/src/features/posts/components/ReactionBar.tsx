import { useEffect, useRef, useState } from 'react';
import { Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { useAuth } from '../../auth/AuthProvider';
import { setReaction, toPostErrorMessage } from '../postsApi';
import type { Post, Reaction, ReactionKind } from '../types';

const REACTIONS: { kind: ReactionKind; label: string }[] = [
  { kind: 'beautiful', label: 'きれい' },
  { kind: 'same_sky', label: '同じ空！' },
  { kind: 'healing', label: '癒された' },
  { kind: 'want_to_go', label: '行ってみたい' },
];

/** タップで付け外しできる、空のリアクション */
export function ReactionBar({ post }: { post: Post }) {
  const { authorizedRequest } = useAuth();
  const [reactions, setReactions] = useState(post.reactions);
  const [error, setError] = useState<string | null>(null);
  const busy = useRef(false);

  // 一覧を読み直したら、新しい数に合わせる
  useEffect(() => setReactions(post.reactions), [post.reactions]);

  const toggle = async (kind: ReactionKind) => {
    if (busy.current) return;
    busy.current = true;
    const previous = reactions;
    const on = !reactions.find((r) => r.kind === kind)?.reacted;
    setReactions(withReaction(reactions, kind, on)); // 先に表示を切り替える
    setError(null);
    try {
      setReactions(await setReaction(authorizedRequest, post.id, kind, on));
    } catch (err) {
      setReactions(previous);
      setError(toPostErrorMessage(err, 'リアクションを送れませんでした'));
    } finally {
      busy.current = false;
    }
  };

  return (
    <View style={styles.container}>
      <View style={styles.row}>
        {REACTIONS.map(({ kind, label }) => {
          const reaction = reactions.find((r) => r.kind === kind);
          const reacted = reaction?.reacted ?? false;
          return (
            <Pressable
              key={kind}
              accessibilityRole="button"
              accessibilityState={{ selected: reacted }}
              accessibilityLabel={reaction ? `${label} ${reaction.count}件` : label}
              hitSlop={{ top: 6, bottom: 6 }}
              onPress={() => toggle(kind)}
              style={({ pressed }) => [styles.chip, reacted && styles.chipOn, pressed && styles.pressed]}
            >
              <Text style={[styles.label, reacted && styles.labelOn]}>{label}</Text>
              {reaction ? <Text style={[styles.count, reacted && styles.labelOn]}>{reaction.count}</Text> : null}
            </Pressable>
          );
        })}
      </View>
      {error ? <Text style={styles.error}>{error}</Text> : null}
    </View>
  );
}

function withReaction(reactions: Reaction[], kind: ReactionKind, on: boolean): Reaction[] {
  const count = (reactions.find((r) => r.kind === kind)?.count ?? 0) + (on ? 1 : -1);
  const others = reactions.filter((r) => r.kind !== kind);
  return count > 0 ? [...others, { kind, count, reacted: on }] : others;
}

const styles = StyleSheet.create({
  container: {
    gap: 6,
    paddingHorizontal: 20,
    paddingTop: 14,
  },
  row: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    columnGap: 6,
    rowGap: 12,
  },
  chip: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 5,
    height: 32,
    borderRadius: 16,
    paddingHorizontal: 11,
    backgroundColor: colors.fill,
  },
  chipOn: {
    backgroundColor: colors.primary,
  },
  pressed: {
    opacity: 0.7,
  },
  label: {
    fontSize: 13,
    fontWeight: '500',
    color: colors.text,
  },
  count: {
    fontSize: 13,
    fontWeight: '600',
    fontVariant: ['tabular-nums'],
    color: colors.subText,
  },
  labelOn: {
    color: colors.onPrimary,
  },
  error: {
    fontSize: 13,
    color: colors.error,
  },
});
