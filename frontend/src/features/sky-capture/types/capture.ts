export type TimeSlot = 'morning' | 'day' | 'evening' | 'night';

export interface GeoCoordinate {
  latitude: number;
  longitude: number;
  accuracy: number | null;
}

export interface SkyCaptureResult {
  photoUri: string;
  capturedAtIso: string; // UTC ISO 8601 文字列
  timeSlot: TimeSlot;
  coordinate: GeoCoordinate | null; // 取得失敗時は null（要件に応じて必須化）
}