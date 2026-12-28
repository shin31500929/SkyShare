// 投稿API（/posts, /uploads/presigned-url）と画像アップロード

import { ApiError } from '../auth/authApi';
import type { AuthorizedRequest } from '../auth/AuthProvider';
import type {
  CreatePostInput,
  LocationSharing,
  PickedImage,
  Post,
  PostList,
  Reaction,
  ReactionKind,
  TimeSlotStatus,
  UploadUrl,
} from './types';

/** 端末のタイムゾーン（IANA名）。取れなければ日本時間 */
export function deviceTimeZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'Asia/Tokyo';
  } catch {
    return 'Asia/Tokyo';
  }
}

/** 今が投稿できる時間帯か、次はいつかを聞く */
export function getCurrentTimeSlot(
  req: AuthorizedRequest,
  location: { latitude: number; longitude: number } | null,
): Promise<TimeSlotStatus> {
  const params = new URLSearchParams({ time_zone: deviceTimeZone() });
  if (location) {
    params.set('latitude', String(location.latitude));
    params.set('longitude', String(location.longitude));
  }
  return req<TimeSlotStatus>(`/time-slots/current?${params.toString()}`);
}

/** サーバーが受け付ける画像の種類と上限（backend の service/post_service.go と合わせる） */
export const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const;
export const MAX_IMAGE_BYTES = 10 * 1024 * 1024;
export const MAX_CAPTION_LENGTH = 500;

/**
 * どの投稿を一覧にするか
 * - all：全員の新着
 * - following：自分とフォロー中のユーザーの新着
 * - user：特定ユーザーの投稿
 */
export type PostSource = { kind: 'all' } | { kind: 'following' } | { kind: 'user'; userId: string };

export function listPosts(req: AuthorizedRequest, source: PostSource, cursor?: string | null): Promise<PostList> {
  const params = new URLSearchParams({ limit: '20' });
  if (cursor) params.set('cursor', cursor);
  if (source.kind === 'following') params.set('feed', 'following');
  const path = source.kind === 'user' ? `/users/${encodeURIComponent(source.userId)}/posts` : '/posts';
  return req<PostList>(`${path}?${params.toString()}`);
}

export function deletePost(req: AuthorizedRequest, id: string): Promise<void> {
  return req<void>(`/posts/${encodeURIComponent(id)}`, { method: 'DELETE' });
}

/** リアクションを付ける・外す。その投稿の最新の数が返る */
export async function setReaction(
  req: AuthorizedRequest,
  postId: string,
  kind: ReactionKind,
  on: boolean,
): Promise<Reaction[]> {
  const res = await req<{ reactions: Reaction[] }>(`/posts/${encodeURIComponent(postId)}/reactions/${kind}`, {
    method: on ? 'PUT' : 'DELETE',
  });
  return res.reactions;
}

function createUploadUrl(req: AuthorizedRequest, contentType: string, sizeBytes: number): Promise<UploadUrl> {
  return req<UploadUrl>('/uploads/presigned-url', {
    method: 'POST',
    body: JSON.stringify({ content_type: contentType, size_bytes: sizeBytes }),
  });
}

function createPost(req: AuthorizedRequest, input: CreatePostInput): Promise<Post> {
  return req<Post>('/posts', { method: 'POST', body: JSON.stringify(input) });
}

/** 署名付きURLへ画像を直接アップロードする（APIサーバーは経由しない） */
async function uploadBlob(upload: UploadUrl, blob: Blob): Promise<void> {
  let response: Response;
  try {
    response = await fetch(upload.upload_url, {
      method: upload.method,
      headers: upload.headers,
      body: blob,
    });
  } catch {
    throw new Error('画像をアップロードできませんでした。通信状況を確認してください。');
  }
  if (!response.ok) {
    throw new Error(`画像のアップロードに失敗しました (${response.status})`);
  }
}

/** 端末の画像URIから中身を読み込む */
async function readImage(uri: string): Promise<Blob> {
  const response = await fetch(uri);
  if (!response.ok) {
    throw new Error('画像を読み込めませんでした。');
  }
  return response.blob();
}

export interface PublishParams {
  image: PickedImage;
  caption: string;
  capturedAt: Date;
  location: { latitude: number; longitude: number } | null;
  /** location があるときだけ使う */
  locationSharing: LocationSharing;
}

/** 画像をアップロードしてから投稿する */
export async function publishPost(req: AuthorizedRequest, params: PublishParams): Promise<Post> {
  const blob = await readImage(params.image.uri);
  const contentType = params.image.mimeType || blob.type;

  if (!(ALLOWED_IMAGE_TYPES as readonly string[]).includes(contentType)) {
    throw new Error('JPEG・PNG・WebP の画像を選んでください。');
  }
  if (blob.size > MAX_IMAGE_BYTES) {
    throw new Error('画像が大きすぎます（10MBまで）。');
  }

  // 1. アップロード先を発行してもらう → 2. 画像をPUT → 3. 投稿を作成
  const upload = await createUploadUrl(req, contentType, blob.size);
  await uploadBlob(upload, blob);

  return createPost(req, {
    image_key: upload.object_key,
    caption: params.caption.trim(),
    captured_at: params.capturedAt.toISOString(),
    time_zone: deviceTimeZone(),
    ...(params.location ? { ...params.location, location_sharing: params.locationSharing } : {}),
  });
}

/** 投稿まわりのエラーを画面表示用の日本語にする */
export function toPostErrorMessage(err: unknown, fallback: string): string {
  if (err instanceof ApiError) {
    switch (err.status) {
      case 0:
      case 401:
        return err.message;
      case 400:
        return `入力内容を確認してください（${err.message}）`;
      case 403:
        return 'この操作はできません。';
      case 404:
        return '投稿が見つかりませんでした。';
      case 409:
        return 'この画像はすでに投稿されています。';
      case 422:
        if (err.code === 'outside_time_slot') {
          return '今は投稿できる時間帯ではありません。日の出・日の入りの前後15分か、昼・夜の通知から2時間のあいだに投稿してください。';
        }
        return '画像のアップロードが完了していません。もう一度お試しください。';
      default:
        return `${fallback} (${err.status})`;
    }
  }
  return err instanceof Error ? err.message : fallback;
}
