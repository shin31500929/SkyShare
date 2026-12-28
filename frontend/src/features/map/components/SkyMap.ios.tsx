// 写真のピンを並べた地図（Apple マップ）
import { useEffect, useState } from 'react';
import { ActivityIndicator, Image, StyleSheet, Text, View } from 'react-native';
import MapView, { Circle, Marker } from 'react-native-maps';

import { colors } from '../../../shared/theme/colors';
import { lastKnownLocation } from '../../posts/currentLocation';
import { BLUR_RADIUS_METERS, regionToBounds, type MapPin, type MapRegion } from '../mapApi';
import type { SkyMapProps } from './SkyMap';

/** 現在地が分からないときに表示する範囲（日本全体） */
const JAPAN: MapRegion = { latitude: 37, longitude: 137.5, latitudeDelta: 18, longitudeDelta: 18 };

export function SkyMap({ pins, selectedKey, onSelect, onBoundsChange }: SkyMapProps) {
  const [initialRegion, setInitialRegion] = useState<MapRegion | null>(null);

  // 位置情報が許可済みなら現在地のまわりから始める（ここでは新しく許可を求めない）
  useEffect(() => {
    let cancelled = false;
    lastKnownLocation().then((coord) => {
      if (!cancelled) setInitialRegion(coord ? { ...coord, latitudeDelta: 0.4, longitudeDelta: 0.4 } : JAPAN);
    });
    return () => {
      cancelled = true;
    };
  }, []);

  if (!initialRegion) {
    return <ActivityIndicator color={colors.subText} style={styles.loading} />;
  }

  const selected = pins.find((pin) => pin.key === selectedKey);
  return (
    <MapView
      style={styles.map}
      initialRegion={initialRegion}
      onMapReady={() => onBoundsChange(regionToBounds(initialRegion))}
      onRegionChangeComplete={(region) => onBoundsChange(regionToBounds(region))}
      onPress={(event) => {
        // ピンを押したときも呼ばれるので、地図そのものを押したときだけ閉じる
        if (event.nativeEvent.action !== 'marker-press') onSelect(null);
      }}
      userInterfaceStyle="light"
      showsPointsOfInterests={false}
    >
      {/* ぼかした投稿は、撮影地がこの円の中のどこかにある */}
      {selected?.approximate ? (
        <Circle
          center={{ latitude: selected.latitude, longitude: selected.longitude }}
          radius={BLUR_RADIUS_METERS}
          fillColor="rgba(27, 143, 210, 0.16)"
          strokeColor="rgba(27, 143, 210, 0.6)"
          strokeWidth={1}
        />
      ) : null}
      {pins.map((pin) => (
        <PhotoMarker key={pin.key} pin={pin} selected={pin.key === selectedKey} onPress={() => onSelect(pin.key)} />
      ))}
    </MapView>
  );
}

function PhotoMarker({ pin, selected, onPress }: { pin: MapPin; selected: boolean; onPress: () => void }) {
  const [loaded, setLoaded] = useState(false);
  const post = pin.posts[0];
  return (
    <Marker
      coordinate={{ latitude: pin.latitude, longitude: pin.longitude }}
      onPress={onPress}
      // 画像が出るまでだけ描き直す（ずっと描き直すと地図が重くなる）
      tracksViewChanges={!loaded}
      zIndex={selected ? 1 : 0}
      accessibilityLabel={`${post.author.display_name || post.author.username}さんの空`}
    >
      <View style={styles.pin}>
        <Image source={{ uri: post.image_url }} style={styles.photo} onLoadEnd={() => setLoaded(true)} />
        {pin.posts.length > 1 ? (
          <View style={styles.count}>
            <Text style={styles.countText}>{pin.posts.length}</Text>
          </View>
        ) : null}
      </View>
    </Marker>
  );
}

const styles = StyleSheet.create({
  map: {
    flex: 1,
  },
  loading: {
    flex: 1,
  },
  pin: {
    width: 56,
    height: 56,
    alignItems: 'center',
    justifyContent: 'center',
  },
  photo: {
    width: 48,
    height: 48,
    borderRadius: 24,
    borderWidth: 3,
    borderColor: '#FFFFFF',
    backgroundColor: colors.border,
  },
  count: {
    position: 'absolute',
    right: 0,
    top: 0,
    minWidth: 20,
    height: 20,
    paddingHorizontal: 5,
    borderRadius: 10,
    alignItems: 'center',
    justifyContent: 'center',
    backgroundColor: colors.primary,
  },
  countText: {
    fontSize: 11,
    fontWeight: '700',
    color: colors.onPrimary,
  },
});
