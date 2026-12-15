// 投稿画面の上に出す「今の時間帯」の案内
import { ActivityIndicator, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { formatClock, TIME_SLOT_LABELS } from '../skyLabels';
import type { TimeSlotStatus, TimeSlotWindow } from '../types';

interface Props {
  status: TimeSlotStatus | null;
  error: string | null;
  hasLocation: boolean;
}

export function TimeSlotBanner({ status, error, hasLocation }: Props) {
  if (error) {
    return (
      <View style={[styles.banner, styles.neutral]}>
        <Text style={styles.sub}>{error}</Text>
      </View>
    );
  }
  if (!status) {
    return (
      <View style={[styles.banner, styles.neutral]}>
        <ActivityIndicator color={colors.sky} />
      </View>
    );
  }

  const current = status.current;
  if (current) {
    const slot = TIME_SLOT_LABELS[current.slot];
    return (
      <View style={[styles.banner, styles.open]} accessibilityRole="summary">
        <Text style={styles.title}>
          {slot.emoji} 今は「{slot.label}」の時間です
        </Text>
        {current.ends_at ? <Text style={styles.sub}>{formatClock(current.ends_at)} まで投稿できます</Text> : null}
      </View>
    );
  }

  return (
    <View style={[styles.banner, styles.closed]} accessibilityRole="summary">
      <Text style={styles.title}>今は投稿できる時間ではありません</Text>
      {status.next ? <Text style={styles.sub}>次は {describeNext(status.next)}</Text> : null}
      {!hasLocation ? (
        <Text style={styles.sub}>位置情報をオンにすると、日の出・日の入りの前後15分にも投稿できます。</Text>
      ) : null}
    </View>
  );
}

function describeNext(next: TimeSlotWindow): string {
  const slot = TIME_SLOT_LABELS[next.slot];
  if (next.starts_at && next.ends_at) {
    return `${slot.emoji} ${slot.label}（${formatClock(next.starts_at)}〜${formatClock(next.ends_at)}）`;
  }
  // 昼・夜は通知が来るまで時刻が分からない
  return `${slot.emoji} ${slot.label}（${slot.rule}）`;
}

const styles = StyleSheet.create({
  banner: {
    borderRadius: 12,
    padding: 12,
    gap: 4,
    borderWidth: 1,
  },
  neutral: {
    backgroundColor: colors.surface,
    borderColor: colors.border,
    alignItems: 'flex-start',
  },
  open: {
    backgroundColor: '#EAF4FF',
    borderColor: '#B9D8FA',
  },
  closed: {
    backgroundColor: '#FFF6E5',
    borderColor: '#F3D9A4',
  },
  title: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  sub: {
    fontSize: 13,
    lineHeight: 19,
    color: colors.subText,
  },
});
