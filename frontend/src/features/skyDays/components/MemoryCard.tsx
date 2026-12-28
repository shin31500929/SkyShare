import { router } from 'expo-router';
import { useEffect, useState } from 'react';
import { Image, Pressable, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { useAuth } from '../../auth/AuthProvider';
import { formatDay, listSkyDays, oneYearBefore, parseDate, skyToday, toDateString, type SkyDay } from '../skyDaysApi';

/** 1年前の同じ日に空を撮っていたら、トップ画面で知らせる（無ければ何も出さない） */
export function MemoryCard({ userId }: { userId: string }) {
  const { authorizedRequest } = useAuth();
  const [day, setDay] = useState<SkyDay | null>(null);
  const date = toDateString(oneYearBefore(skyToday()));

  useEffect(() => {
    let cancelled = false;
    listSkyDays(authorizedRequest, userId, date, date)
      .then((days) => !cancelled && setDay(days[0] ?? null))
      .catch((err) => console.warn('1年前の空を確認できませんでした', err));
    return () => {
      cancelled = true;
    };
  }, [authorizedRequest, userId, date]);

  const shownDate = parseDate(day?.date);
  if (!day || !shownDate) return null;

  return (
    <Pressable
      accessibilityRole="link"
      accessibilityLabel={`1年前の空 ${formatDay(shownDate)}`}
      onPress={() => router.push(`/users/${userId}/calendar?date=${day.date}`)}
      style={({ pressed }) => [styles.card, pressed && styles.pressed]}
    >
      <View style={styles.photos}>
        {day.slots.map((s) => (
          <Image key={s.post_id} source={{ uri: s.image_url }} style={styles.photo} resizeMode="cover" />
        ))}
      </View>
      <View style={styles.text}>
        <Text style={styles.title}>1年前の空</Text>
        <Text style={styles.date}>{formatDay(shownDate)}</Text>
      </View>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  card: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 14,
    marginBottom: 16,
    padding: 10,
    borderRadius: 16,
    backgroundColor: colors.fill,
  },
  pressed: {
    opacity: 0.7,
  },
  photos: {
    flexDirection: 'row',
    width: 96,
    height: 56,
    borderRadius: 10,
    overflow: 'hidden',
  },
  photo: {
    flex: 1,
    height: '100%',
  },
  text: {
    flex: 1,
    gap: 2,
  },
  title: {
    fontSize: 15,
    fontWeight: '700',
    color: colors.text,
  },
  date: {
    fontSize: 13,
    color: colors.subText,
  },
});
