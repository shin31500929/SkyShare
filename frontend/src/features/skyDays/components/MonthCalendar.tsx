import { Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { SLOT_COLORS } from '../../../shared/theme/sky';
import { formatDay, SLOT_ORDER, toDateString, type SkyDay } from '../skyDaysApi';

interface Props {
  /** その月の1日 */
  month: Date;
  days: SkyDay[];
  selected: string;
  onSelect: (date: string) => void;
}

/** 1か月の空の色。1マスに、その日撮った空の色を早朝から夜の順に上から重ねる */
export function MonthCalendar({ month, days, selected, onSelect }: Props) {
  const byDate = new Map(days.map((d) => [d.date, d]));

  return (
    <View>
      <View style={[styles.week, styles.weekdays]}>
        {['日', '月', '火', '水', '木', '金', '土'].map((label) => (
          <Text key={label} style={[styles.cell, styles.weekday]}>
            {label}
          </Text>
        ))}
      </View>
      <View style={styles.weeks}>
        {weeksOf(month).map((week, w) => (
          <View key={w} style={styles.week}>
            {week.map((date, i) => {
              if (!date) return <View key={i} style={styles.cell} />;
              const key = toDateString(date);
              const day = byDate.get(key);
              const isSelected = key === selected;
              return (
                <Pressable
                  key={i}
                  accessibilityRole="button"
                  accessibilityState={{ selected: isSelected }}
                  accessibilityLabel={`${formatDay(date)} ${day ? `${day.slots.length}枚の空` : '投稿なし'}`}
                  onPress={() => onSelect(key)}
                  style={styles.cell}
                >
                  <View style={[styles.ring, isSelected && styles.ringSelected]}>
                    <View style={styles.swatch}>
                      {SLOT_ORDER.map((slot) => {
                        const sky = day?.slots.find((s) => s.slot === slot);
                        return sky ? (
                          <View key={slot} style={[styles.band, { backgroundColor: sky.color ?? SLOT_COLORS[slot] }]} />
                        ) : null;
                      })}
                    </View>
                  </View>
                  <Text style={[styles.number, isSelected && styles.numberSelected]}>{date.getDate()}</Text>
                </Pressable>
              );
            })}
          </View>
        ))}
      </View>
    </View>
  );
}

/** 月を日曜始まりの週に分ける。その月でない曜日は null */
function weeksOf(month: Date): (Date | null)[][] {
  const count = new Date(month.getFullYear(), month.getMonth() + 1, 0).getDate();
  const offset = month.getDay();
  return Array.from({ length: Math.ceil((offset + count) / 7) }, (_, w) =>
    Array.from({ length: 7 }, (_, i) => {
      const day = w * 7 + i - offset + 1;
      return day >= 1 && day <= count ? new Date(month.getFullYear(), month.getMonth(), day) : null;
    }),
  );
}

const styles = StyleSheet.create({
  week: {
    flexDirection: 'row',
  },
  weekdays: {
    paddingBottom: 6,
  },
  weeks: {
    gap: 6,
  },
  cell: {
    flex: 1,
    alignItems: 'center',
    paddingHorizontal: 1,
  },
  weekday: {
    textAlign: 'center',
    fontSize: 12,
    color: colors.subText,
  },
  ring: {
    width: '100%',
    aspectRatio: 1,
    padding: 2,
    borderWidth: 2,
    borderColor: 'transparent',
    borderRadius: 13,
  },
  ringSelected: {
    borderColor: colors.primary,
  },
  swatch: {
    flex: 1,
    borderRadius: 9,
    overflow: 'hidden',
    backgroundColor: colors.fill,
  },
  band: {
    flex: 1,
  },
  number: {
    fontSize: 12,
    lineHeight: 18,
    fontVariant: ['tabular-nums'],
    color: colors.subText,
  },
  numberSelected: {
    fontWeight: '700',
    color: colors.text,
  },
});
