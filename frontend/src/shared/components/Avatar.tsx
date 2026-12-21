import { StyleSheet, Text, View } from 'react-native';

import type { TimeSlot } from '../../features/posts/types';
import { upperSkyGradient } from '../theme/sky';

const SLOTS: TimeSlot[] = ['morning', 'day', 'evening', 'night'];

/** 名前の頭文字を、名前ごとに決まる空の色の丸に表示する（アバター画像は未対応） */
export function Avatar({ name, size = 36 }: { name: string; size?: number }) {
  const chars = Array.from(name);
  const sum = chars.reduce((total, char) => total + (char.codePointAt(0) ?? 0), 0);
  return (
    <View
      style={[
        styles.circle,
        { width: size, height: size, borderRadius: size / 2, backgroundImage: upperSkyGradient(SLOTS[sum % SLOTS.length]) },
      ]}
    >
      <Text style={[styles.text, { fontSize: size * 0.4 }]}>{chars[0]}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  circle: {
    alignItems: 'center',
    justifyContent: 'center',
    overflow: 'hidden',
  },
  text: {
    color: '#FFFFFF',
    fontWeight: '600',
  },
});
