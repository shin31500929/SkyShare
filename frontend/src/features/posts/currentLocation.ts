// 投稿に付ける現在地を取得する（取れなければ null。位置情報なしで投稿できる）

import * as Location from 'expo-location';

export type Coordinate = { latitude: number; longitude: number };

export async function getCurrentLocation(): Promise<Coordinate | null> {
  try {
    const permission = await Location.requestForegroundPermissionsAsync();
    if (!permission.granted) {
      return null;
    }
    const position = await Location.getCurrentPositionAsync({
      accuracy: Location.Accuracy.Balanced,
    });
    return {
      latitude: position.coords.latitude,
      longitude: position.coords.longitude,
    };
  } catch (err) {
    console.warn('現在地を取得できませんでした', err);
    return null;
  }
}

/** 位置情報が許可済みなら、最後に分かっている位置（通知の時刻や地図の初期位置用）。新しく許可は求めない */
export async function lastKnownLocation(): Promise<Coordinate | null> {
  try {
    const permission = await Location.getForegroundPermissionsAsync();
    if (!permission.granted) return null;
    const position = await Location.getLastKnownPositionAsync();
    return position ? { latitude: position.coords.latitude, longitude: position.coords.longitude } : null;
  } catch {
    return null;
  }
}
