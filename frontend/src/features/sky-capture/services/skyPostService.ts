// src/features/sky-capture/services/skyPostService.ts
import type { SkyCaptureResult } from '../types/capture';
import {
  requestPresignedUploadUrl,
  uploadImageToR2WithPresignedUrl,
} from './r2UploadService';

function inferImageMeta(photoUri: string): {
  contentType: string;
  fileExtension: string;
} {
  const cleanUri = photoUri.split('?')[0].toLowerCase();
  if (cleanUri.endsWith('.png')) {
    return { contentType: 'image/png', fileExtension: 'png' };
  }
  if (cleanUri.endsWith('.heic')) {
    return { contentType: 'image/heic', fileExtension: 'heic' };
  }
  return { contentType: 'image/jpeg', fileExtension: 'jpg' };
}

export async function publishSkyCapture(params: {
  apiBaseUrl: string;
  captureResult: SkyCaptureResult;
  authToken?: string;
}): Promise<{ postId: string }> {
  const { apiBaseUrl, captureResult, authToken } = params;
  const { contentType, fileExtension } = inferImageMeta(captureResult.photoUri);

  // 1. 署名付きURLを取得
  const presigned = await requestPresignedUploadUrl(
    apiBaseUrl,
    { contentType, fileExtension },
    authToken
  );

  // 2. Cloudflare R2 へ直接アップロード
  await uploadImageToR2WithPresignedUrl({
    photoUri: captureResult.photoUri,
    uploadUrl: presigned.uploadUrl,
    contentType,
  });

  try {
  // 3. 投稿APIへメタデータと objectKey を送信（座標の1kmオフセットやDB保存はバックエンド側で実施）
  const postResponse = await fetch(`${apiBaseUrl}/posts`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(authToken ? { Authorization: `Bearer ${authToken}` } : {}),
    },
    body: JSON.stringify({
      objectKey: presigned.objectKey,
      capturedAtIso: captureResult.capturedAtIso,
      timeSlot: captureResult.timeSlot,
      coordinate: captureResult.coordinate,
    }),
  });

  if (!postResponse.ok) {
    const errorText = await postResponse.text().catch(() => '');
    throw new Error(
      `投稿データの保存に失敗しました (status: ${postResponse.status}) ${errorText}`
    );
  }

  return (await postResponse.json()) as { postId: string };
  } catch (error) {
    await fetch(
      `${apiBaseUrl}/uploads/${encodeURIComponent(presigned.objectKey)}`,
      {
        method: 'DELETE',
        ...(authToken
          ? { headers: { Authorization: 'Bearer ' + authToken } }
          : {}),
      }
    ).catch(() => undefined);
    throw error;
  }
}