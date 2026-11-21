import { useCallback, useState } from 'react';
import type { CameraPhotoOutput } from 'react-native-vision-camera';
import { getCurrentCoordinate } from '../services/locationService';
import { SkyCaptureResult } from '../types/capture';
import { resolveTimeSlot } from '../../../shared/utils/timeSlot';

export function useSkyCapture(photoOutput: CameraPhotoOutput | null) {
  const [isCapturing, setIsCapturing] = useState(false);
  const [captureResult, setCaptureResult] = useState<SkyCaptureResult | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const captureSky = useCallback(async () => {
    if (!photoOutput || isCapturing) return;

    setIsCapturing(true);
    setErrorMessage(null);

    try {
      // 1. PhotoOutput 経由で撮影
      // ※ 引数や戻り値（path / uri など）は CameraPhotoOutput.nitro.d.ts / Photo.nitro.d.ts の型に合わせて調整してください
      const photo = await photoOutput.capturePhoto({ flashMode: 'off' }, {});

      // 2. 撮影時刻の確定（UTC ISO文字列 & 時間帯）
      const capturedAt = new Date();
      const capturedAtIso = capturedAt.toISOString();
      const timeSlot = resolveTimeSlot(capturedAt);

      // 3. 現在地の取得
      let coordinate = null;
      try {
        coordinate = await getCurrentCoordinate(8000);
      } catch (locErr) {
        setErrorMessage(
          locErr instanceof Error
            ? `${locErr.message}（位置情報なしで続行できます）`
            : '位置情報を取得できませんでした。'
        );
      }

      // photo 側のパス/URIプロパティ（例: photo.path または photo.uri）に合わせて調整してください
      const rawPath = (photo as { path?: string; uri?: string }).path ??
        (photo as { path?: string; uri?: string }).uri ??
        '';
      const fileUri = rawPath.startsWith('file://') ? rawPath : `file://${rawPath}`;

      const result: SkyCaptureResult = {
        photoUri: fileUri,
        capturedAtIso,
        timeSlot,
        coordinate,
      };

      setCaptureResult(result);
      return result;
    } catch (err) {
      setErrorMessage(
        err instanceof Error ? err.message : '撮影処理中にエラーが発生しました。'
      );
      return null;
    } finally {
      setIsCapturing(false);
    }
  }, [photoOutput, isCapturing]);

  const resetCapture = useCallback(() => {
    setCaptureResult(null);
    setErrorMessage(null);
  }, []);

  return {
    isCapturing,
    captureResult,
    errorMessage,
    captureSky,
    resetCapture,
  };
}