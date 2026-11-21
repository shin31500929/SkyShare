import Geolocation from '@react-native-community/geolocation';
import { GeoCoordinate } from '../types/capture';

export function getCurrentCoordinate(timeoutMs = 8000): Promise<GeoCoordinate> {
  return new Promise((resolve, reject) => {
    Geolocation.getCurrentPosition(
      (position) => {
        resolve({
          latitude: position.coords.latitude,
          longitude: position.coords.longitude,
          accuracy: position.coords.accuracy ?? null,
        });
      },
      (error) => {
        reject(new Error(`位置情報の取得に失敗しました: ${error.message}`));
      },
      {
        enableHighAccuracy: true,
        timeout: timeoutMs,
        maximumAge: 10000, // 10秒以内のキャッシュ座標を許容（高速化）
      }
    );
  });
}