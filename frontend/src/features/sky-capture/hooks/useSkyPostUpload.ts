// src/features/sky-capture/hooks/useSkyPostUpload.ts

import { useCallback, useState } from 'react';
import {
  requestPresignedUploadUrl,
  uploadImageToR2,
} from '../services/r2UploadService';

export interface SkyPostPayload {
  photoUri: string;
  capturedAt: string;
  latitude?: number;
  longitude?: number;
  skyHexColor?: string;
}

export interface CreatePostResponse {
  id: string;
  objectKey: string;
}

interface UseSkyPostUploadOptions {
  apiBaseUrl: string;
  authToken?: string;
  contentType?: string;
  fileExtension?: string;
}

export function useSkyPostUpload({
  apiBaseUrl,
  authToken,
  contentType = 'image/jpeg',
  fileExtension = 'jpg',
}: UseSkyPostUploadOptions) {
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const submitSkyPost = useCallback(
    async (payload: SkyPostPayload): Promise<CreatePostResponse | null> => {
      setIsSubmitting(true);
      setError(null);

      try {
        // 1. Presigned URLの取得〜R2へのPUTアップロードを実行
        const objectKey = await uploadImageToR2({
          fileUri: payload.photoUri,
          contentType,
          fileExtension,
          getPresignedUrl: (params) =>
            requestPresignedUploadUrl(apiBaseUrl, params, authToken),
        });

        // 2. アップロード完了後、投稿作成APIへメタデータとobjectKeyを送信
        const response = await fetch(`${apiBaseUrl}/posts`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
            ...(authToken ? { Authorization: `Bearer ${authToken}` } : {}),
          },
          body: JSON.stringify({
            objectKey,
            capturedAt: payload.capturedAt,
            latitude: payload.latitude,
            longitude: payload.longitude,
            skyHexColor: payload.skyHexColor,
          }),
        });

        if (!response.ok) {
          const errorBody = await response.text().catch(() => '');
          throw new Error(
            `投稿の保存に失敗しました (status: ${response.status}) ${errorBody}`
          );
        }

        return (await response.json()) as CreatePostResponse;
      } catch (err) {
        const message =
          err instanceof Error ? err.message : '予期しないエラーが発生しました。';
        setError(message);
        return null;
      } finally {
        setIsSubmitting(false);
      }
    },
    [apiBaseUrl, authToken, contentType, fileExtension]
  );

  const resetError = useCallback(() => {
    setError(null);
  }, []);

  return {
    submitSkyPost,
    isSubmitting,
    error,
    resetError,
  };
}