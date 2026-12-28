import { StyleSheet, View } from 'react-native';

import { colors } from '../theme/colors';

interface Props {
  name: 'search' | 'plus' | 'back' | 'camera' | 'map';
  color?: string;
}

/** View だけで描く 20×20 の線画アイコン（読み上げは親の accessibilityLabel に任せる） */
export function Icon({ name, color = colors.text }: Props) {
  const line = { backgroundColor: color };
  const outline = { borderColor: color };
  return (
    <View style={styles.box} accessible={false}>
      {name === 'search' ? (
        <>
          <View style={[styles.lens, outline]} />
          <View style={[styles.handle, line]} />
        </>
      ) : null}
      {name === 'plus' ? (
        <>
          <View style={[styles.horizontal, line]} />
          <View style={[styles.vertical, line]} />
        </>
      ) : null}
      {name === 'back' ? <View style={[styles.chevron, outline]} /> : null}
      {name === 'map' ? (
        <>
          <View style={[styles.pin, outline]} />
          <View style={[styles.pinDot, line]} />
        </>
      ) : null}
      {name === 'camera' ? (
        <>
          <View style={[styles.cameraTop, line]} />
          <View style={[styles.cameraBody, outline]} />
          <View style={[styles.cameraLens, outline]} />
        </>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  box: { width: 20, height: 20 },
  lens: { position: 'absolute', left: 2, top: 2, width: 13, height: 13, borderRadius: 6.5, borderWidth: 1.8 },
  handle: {
    position: 'absolute',
    left: 12,
    top: 14.6,
    width: 7,
    height: 1.8,
    borderRadius: 1,
    transform: [{ rotate: '45deg' }],
  },
  horizontal: { position: 'absolute', left: 3, top: 9.1, width: 14, height: 1.8, borderRadius: 1 },
  vertical: { position: 'absolute', left: 9.1, top: 3, width: 1.8, height: 14, borderRadius: 1 },
  chevron: {
    position: 'absolute',
    left: 6,
    top: 4.5,
    width: 11,
    height: 11,
    borderLeftWidth: 1.8,
    borderBottomWidth: 1.8,
    transform: [{ rotate: '45deg' }],
  },
  // 右下だけ角を残した円を45度回して、しずく形のピンにする
  pin: {
    position: 'absolute',
    left: 3,
    top: 1,
    width: 14,
    height: 14,
    borderWidth: 1.8,
    borderRadius: 7,
    borderBottomRightRadius: 1,
    transform: [{ rotate: '45deg' }],
  },
  pinDot: { position: 'absolute', left: 8, top: 6, width: 4, height: 4, borderRadius: 2 },
  cameraTop: { position: 'absolute', left: 7, top: 2.5, width: 6, height: 2, borderRadius: 1 },
  cameraBody: { position: 'absolute', left: 1, top: 4, width: 18, height: 13, borderRadius: 3.5, borderWidth: 1.6 },
  cameraLens: { position: 'absolute', left: 6.5, top: 7, width: 7, height: 7, borderRadius: 3.5, borderWidth: 1.6 },
});
