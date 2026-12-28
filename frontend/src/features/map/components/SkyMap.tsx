// 地図を使えない環境（Web・Android）では、写真を並べて表示する
// （Androidの地図には Google Maps のAPIキーが必要。用意したら SkyMap.ios.tsx と共通にできる）
import { useEffect } from 'react';
import { Image, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { WORLD, type MapBounds, type MapPin } from '../mapApi';

export interface SkyMapProps {
  pins: MapPin[];
  selectedKey: string | null;
  onSelect: (key: string | null) => void;
  /** 表示する範囲が変わった */
  onBoundsChange: (bounds: MapBounds) => void;
}

export function SkyMap({ pins, selectedKey, onSelect, onBoundsChange }: SkyMapProps) {
  useEffect(() => {
    onBoundsChange(WORLD);
  }, [onBoundsChange]);

  return (
    <ScrollView contentContainerStyle={styles.content}>
      <Text style={styles.note}>地図はiOSアプリで見られます。ここでは最近1週間の投稿を並べています。</Text>
      <View style={styles.grid}>
        {pins.map((pin) => (
          <Pressable
            key={pin.key}
            accessibilityRole="button"
            accessibilityLabel={`${pin.posts[0].author.display_name || pin.posts[0].author.username}さんの空`}
            onPress={() => onSelect(pin.key)}
            style={[styles.cell, pin.key === selectedKey && styles.selected]}
          >
            <Image source={{ uri: pin.posts[0].image_url }} style={styles.image} resizeMode="cover" />
          </Pressable>
        ))}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  content: {
    width: '100%',
    maxWidth: 520,
    alignSelf: 'center',
    padding: 20,
    paddingBottom: 180,
    gap: 16,
  },
  note: {
    fontSize: 13,
    lineHeight: 20,
    color: colors.subText,
  },
  grid: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    gap: 6,
  },
  cell: {
    width: '32%',
    aspectRatio: 4 / 5,
    borderRadius: 10,
    overflow: 'hidden',
    backgroundColor: colors.fill,
    borderWidth: 3,
    borderColor: 'transparent',
  },
  selected: {
    borderColor: colors.primary,
  },
  image: {
    width: '100%',
    height: '100%',
  },
});
