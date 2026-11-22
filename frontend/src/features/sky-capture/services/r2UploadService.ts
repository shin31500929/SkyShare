// src/features/sky-capture/services/r2UploadService.ts

export interface PresignedUploadResponse {
  uploadUrl: string;
  objectKey: string;
  publicUrl?: string;
}

export interface RequestPresignedUrlParams {
  contentType: string;
  fileExtension: string;
}

export type UploadImageParams = {
  fileUri: string;
  contentType?: string;
  fileExtension?: string;
  getPresignedUrl: (
    params: RequestPresignedUrlParams
  ) => Promise<PresignedUploadResponse>;
};

/**
 * バックエンドAPIから署名付きURLを取得する
 * ※ エンドポイントURL・認証方式・レスポンス形式はバックエンド実装に合わせて変更してください
 */
export async function requestPresignedUploadUrl(
  apiBaseUrl: string,
  params: RequestPresignedUrlParams,
  authToken?: string
): Promise<PresignedUploadResponse> {
  const response = await fetch(`${apiBaseUrl}/uploads/presigned-url`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...(authToken ? { Authorization: `Bearer ${authToken}` } : {}),
    },
    body: JSON.stringify(params),
  });

  if (!response.ok) {
    const errorText = await response.text().catch(() => '');
    throw new Error(
      `署名付きURLの取得に失敗しました (status: ${response.status}) ${errorText}`
    );
  }

  return (await response.json()) as PresignedUploadResponse;
}

/**
 * ローカルファイルURI（file://...）を読み込み、署名付きURLへPUTアップロードする
 */
export async function uploadImageToR2WithPresignedUrl(params: {
  photoUri: string;
  uploadUrl: string;
  contentType: string;
}): Promise<void> {
  const { photoUri, uploadUrl, contentType } = params;

  if (!photoUri) {
    throw new Error('アップロード対象の画像URIが空です。');
  }

  const fileResponse = await fetch(photoUri);
  if (!fileResponse.ok) {
    throw new Error('ローカル画像ファイルの読み込みに失敗しました。');
  }

  const blob = await fileResponse.blob();

  const uploadResponse = await fetch(uploadUrl, {
    method: 'PUT',
    headers: {
      'Content-Type': contentType,
    },
    body: blob,
  });

  if (!uploadResponse.ok) {
    const responseBody = await uploadResponse.text().catch(() => '');
    throw new Error(
      `Cloudflare R2へのアップロードに失敗しました (status: ${uploadResponse.status}) ${responseBody}`
    );
  }
}

/**
 * Presigned URL取得からR2へのPUTアップロードまでを一括実行し、objectKeyを返す
 */
export async function uploadImageToR2({
  fileUri,
  contentType = 'image/jpeg',
  fileExtension = 'jpg',
  getPresignedUrl,
}: UploadImageParams): Promise<string> {
  const { uploadUrl, objectKey } = await getPresignedUrl({
    contentType,
    fileExtension,
  });

  await uploadImageToR2WithPresignedUrl({
    photoUri: fileUri,
    uploadUrl,
    contentType,
  });

  return objectKey;
}