// 空カレンダー：1か月分の空の色と、選んだ日の4分割グリッド
import { useLocalSearchParams } from 'expo-router';
import { useCallback, useEffect, useRef, useState } from 'react';
import { ActivityIndicator, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { useAuth } from '../../../features/auth/AuthProvider';
import { SignedInOnly } from '../../../features/auth/SignedInOnly';
import { toPostErrorMessage } from '../../../features/posts/postsApi';
import { DayGrid } from '../../../features/skyDays/components/DayGrid';
import { MonthCalendar } from '../../../features/skyDays/components/MonthCalendar';
import { formatDay, listSkyDays, parseDate, skyToday, toDateString, type SkyDay } from '../../../features/skyDays/skyDaysApi';
import { Icon } from '../../../shared/components/Icon';
import { ScreenHeader } from '../../../shared/components/ScreenHeader';
import { colors } from '../../../shared/theme/colors';

export default function CalendarScreen() {
  const { id, date } = useLocalSearchParams<{ id: string; date?: string }>();
  return (
    <SignedInOnly>
      <Calendar key={`${id} ${date}`} userId={id} initialDate={date} />
    </SignedInOnly>
  );
}

function firstOfMonth(d: Date, offset = 0): Date {
  return new Date(d.getFullYear(), d.getMonth() + offset, 1);
}

function Calendar({ userId, initialDate }: { userId: string; initialDate?: string }) {
  const { authorizedRequest } = useAuth();
  const [selected, setSelected] = useState(() => parseDate(initialDate) ?? skyToday());
  const [month, setMonth] = useState(() => firstOfMonth(selected));
  const [days, setDays] = useState<SkyDay[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const latestRequest = useRef(0);

  // 月を続けて切り替えたとき、古い月の応答は使わない
  const load = useCallback(async () => {
    const request = ++latestRequest.current;
    setDays(null);
    setError(null);
    try {
      const last = new Date(month.getFullYear(), month.getMonth() + 1, 0);
      const found = await listSkyDays(authorizedRequest, userId, toDateString(month), toDateString(last));
      if (request === latestRequest.current) setDays(found);
    } catch (err) {
      if (request === latestRequest.current) setError(toPostErrorMessage(err, 'カレンダーを読み込めませんでした'));
    }
  }, [authorizedRequest, month, userId]);

  useEffect(() => {
    load();
  }, [load]);

  const isLatestMonth = month >= firstOfMonth(new Date());
  const selectedKey = toDateString(selected);
  const selectedInMonth = selected >= month && selected < firstOfMonth(month, 1);
  const selectedDay = days?.find((d) => d.date === selectedKey);

  return (
    <SafeAreaView style={styles.safeArea} edges={['top', 'left', 'right']}>
      <ScreenHeader title="空カレンダー" right={!days && !error ? <ActivityIndicator color={colors.subText} /> : null} />
      <ScrollView contentContainerStyle={styles.content}>
        <View style={styles.monthRow}>
          <Text style={styles.month}>
            {month.getFullYear()}年{month.getMonth() + 1}月
          </Text>
          <View style={styles.arrows}>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="前の月"
              onPress={() => setMonth(firstOfMonth(month, -1))}
              style={styles.arrow}
            >
              <Icon name="back" />
            </Pressable>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="次の月"
              accessibilityState={{ disabled: isLatestMonth }}
              disabled={isLatestMonth}
              onPress={() => setMonth(firstOfMonth(month, 1))}
              style={[styles.arrow, styles.next, isLatestMonth && styles.disabled]}
            >
              <Icon name="back" />
            </Pressable>
          </View>
        </View>

        <MonthCalendar
          month={month}
          days={days ?? []}
          selected={selectedKey}
          onSelect={(key) => setSelected(parseDate(key) ?? selected)}
        />

        {error ? (
          <View style={styles.errorBox} accessibilityRole="alert">
            <Text style={styles.errorText}>{error}</Text>
            <Pressable accessibilityRole="button" onPress={load} style={styles.retry}>
              <Text style={styles.retryText}>もう一度読み込む</Text>
            </Pressable>
          </View>
        ) : null}

        {selectedInMonth && days ? (
          <View style={styles.day}>
            <Text style={styles.dayTitle}>{formatDay(selected)}</Text>
            {selectedDay ? <DayGrid slots={selectedDay.slots} /> : <Text style={styles.empty}>この日の空はありません</Text>}
          </View>
        ) : null}
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safeArea: {
    flex: 1,
    backgroundColor: colors.background,
  },
  content: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    gap: 14,
    paddingHorizontal: 20,
    paddingTop: 8,
    paddingBottom: 64,
  },
  monthRow: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
  },
  month: {
    fontSize: 26,
    fontWeight: '700',
    letterSpacing: -0.5,
    color: colors.text,
  },
  arrows: {
    flexDirection: 'row',
    marginRight: -12,
  },
  arrow: {
    width: 44,
    height: 44,
    alignItems: 'center',
    justifyContent: 'center',
  },
  next: {
    transform: [{ rotate: '180deg' }],
  },
  disabled: {
    opacity: 0.25,
  },
  day: {
    gap: 12,
    paddingTop: 14,
  },
  dayTitle: {
    fontSize: 17,
    fontWeight: '600',
    color: colors.text,
  },
  empty: {
    fontSize: 14,
    color: colors.subText,
  },
  errorBox: {
    gap: 4,
    borderRadius: 12,
    padding: 12,
    backgroundColor: colors.errorBackground,
  },
  errorText: {
    fontSize: 14,
    color: colors.error,
  },
  retry: {
    minHeight: 44,
    alignSelf: 'flex-start',
    justifyContent: 'center',
  },
  retryText: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.text,
  },
});
