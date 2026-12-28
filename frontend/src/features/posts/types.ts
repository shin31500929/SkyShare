export interface PostAuthor {
  id: string;
  username: string;
  display_name: string;
  avatar_key: string;
}

/** 位置をほかの人にどこまで見せるか：地図に出さない / 約1km以内でずらす / 正確な位置 */
export type LocationSharing = 'private' | 'approximate' | 'exact';

export interface Post {
  id: string;
  image_url: string;
  caption: string;
  captured_at: string;
  created_at: string;
  author: PostAuthor;
  is_mine: boolean;
  /** 本人の投稿にだけ返る */
  location: { latitude: number; longitude: number } | null;
  /** 地図に出す位置（地図に出さない投稿は null） */
  map_location: { latitude: number; longitude: number; approximate: boolean } | null;
  /** 時間帯（この機能より前の投稿は null） */
  time_slot: TimeSlot | null;
  slot_date: string | null;
  /** 撮影地のタイムゾーン（IANA名） */
  time_zone: string | null;
  /** 撮影地のその日の日の出・日の入り */
  sunrise_at: string | null;
  sunset_at: string | null;
  /** 撮影時の天気（位置情報なし・取得失敗なら null） */
  weather: PostWeather | null;
  /** 写真から取り出した空の色（#RRGGBB。取り出せなかったら null） */
  sky_color: string | null;
  /** 付いているリアクションだけ */
  reactions: Reaction[];
}

export type ReactionKind = 'beautiful' | 'same_sky' | 'healing' | 'want_to_go';

export interface Reaction {
  kind: ReactionKind;
  count: number;
  /** 自分が付けているか */
  reacted: boolean;
}

export type TimeSlot = 'morning' | 'day' | 'evening' | 'night';

export interface PostWeather {
  /** WMO天気コード */
  code: number;
  temperature_c: number;
  cloud_cover: number;
}

/** GET /time-slots/current の時間帯1つ分。昼・夜は始まるまで時刻が null */
export interface TimeSlotWindow {
  slot: TimeSlot;
  date: string;
  starts_at: string | null;
  ends_at: string | null;
}

export interface TimeSlotStatus {
  current: TimeSlotWindow | null;
  next: TimeSlotWindow | null;
  sunrise_at: string | null;
  sunset_at: string | null;
}

export interface PostList {
  posts: Post[];
  next_cursor: string | null;
}

export interface UploadUrl {
  object_key: string;
  upload_url: string;
  method: string;
  headers: Record<string, string>;
  expires_at: string;
}

export interface CreatePostInput {
  image_key: string;
  caption: string;
  captured_at: string;
  latitude?: number;
  longitude?: number;
  location_sharing?: LocationSharing;
  /** 端末のタイムゾーン（IANA名） */
  time_zone: string;
}

/** 投稿する画像（端末のURI と 種類・サイズ） */
export interface PickedImage {
  uri: string;
  mimeType: string;
  width: number;
  height: number;
}
