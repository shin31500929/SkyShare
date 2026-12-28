import { Image, StyleSheet, Text, View } from 'react-native';

import { colors } from '../../../shared/theme/colors';
import { skyGradient, SLOT_COLORS } from '../../../shared/theme/sky';
import { TIME_SLOT_LABELS } from '../../posts/skyLabels';
import type { TimeSlot } from '../../posts/types';
import { SLOT_ORDER, type SkySlot } from '../skyDaysApi';

/** 1日の空：早朝・昼・夕方・夜の4分割。4枠そろうと、空の色のパレットが付く */
export function DayGrid({ slots }: { slots: SkySlot[] }) {
  const bySlot = new Map(slots.map((s) => [s.slot, s]));
  const complete = SLOT_ORDER.every((slot) => bySlot.has(slot));

  return (
    <View style={styles.frame}>
      {[SLOT_ORDER.slice(0, 2), SLOT_ORDER.slice(2)].map((row) => (
        <View key={row[0]} style={styles.row}>
          {row.map((slot) => (
            <Tile key={slot} slot={slot} sky={bySlot.get(slot)} />
          ))}
        </View>
      ))}
      {complete ? (
        <View style={styles.palette}>
          {SLOT_ORDER.map((slot) => {
            const color = bySlot.get(slot)?.color ?? SLOT_COLORS[slot];
            return (
              <View key={slot} style={styles.paletteItem}>
                <View style={[styles.paletteColor, { backgroundColor: color }]} />
                <Text style={styles.hex}>{color}</Text>
              </View>
            );
          })}
        </View>
      ) : null}
    </View>
  );
}

function Tile({ slot, sky }: { slot: TimeSlot; sky?: SkySlot }) {
  const { label } = TIME_SLOT_LABELS[slot];
  return (
    <View style={styles.tile} accessible accessibilityLabel={sky ? `${label}の空の写真` : `${label}はまだありません`}>
      {sky ? (
        <Image source={{ uri: sky.image_url }} style={styles.fill} resizeMode="cover" />
      ) : (
        <View style={[styles.fill, styles.missing, { backgroundImage: skyGradient(slot) }]} />
      )}
      <View style={[styles.labelArea, sky && styles.shade]}>
        <Text style={[styles.label, sky && styles.labelOnPhoto]}>{label}</Text>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  frame: {
    gap: 3,
    borderRadius: 18,
    overflow: 'hidden',
  },
  row: {
    flexDirection: 'row',
    gap: 3,
  },
  tile: {
    flex: 1,
    aspectRatio: 1,
    overflow: 'hidden',
    backgroundColor: colors.fill,
  },
  fill: {
    ...StyleSheet.absoluteFill,
    width: '100%',
    height: '100%',
  },
  missing: {
    opacity: 0.16,
  },
  labelArea: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    paddingHorizontal: 14,
    paddingTop: 36,
    paddingBottom: 12,
  },
  shade: {
    backgroundImage: 'linear-gradient(to bottom, rgba(6, 10, 24, 0), rgba(6, 10, 24, 0.6))',
  },
  label: {
    fontSize: 14,
    fontWeight: '600',
    color: colors.subText,
  },
  labelOnPhoto: {
    color: '#FFFFFF',
  },
  palette: {
    flexDirection: 'row',
  },
  paletteItem: {
    flex: 1,
    gap: 6,
  },
  paletteColor: {
    height: 44,
  },
  hex: {
    textAlign: 'center',
    fontSize: 11,
    letterSpacing: 0.3,
    color: colors.subText,
  },
});
