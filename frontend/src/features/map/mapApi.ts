// 地図の投稿（GET /map/posts）と、地図の範囲・ピンの計算

import type { AuthorizedRequest } from '../auth/AuthProvider';
import type { Post } from '../posts/types';

/** 地図に表示している範囲。minLng > maxLng なら日付変更線をまたぐ */
export interface MapBounds {
  minLat: number;
  maxLat: number;
  minLng: number;
  maxLng: number;
}

export interface MapRegion {
  latitude: number;
  longitude: number;
  latitudeDelta: number;
  longitudeDelta: number;
}

export const WORLD: MapBounds = { minLat: -90, maxLat: 90, minLng: -180, maxLng: 180 };

/** ぼかした投稿がずれている最大の距離（backend の geo/blur.go と合わせる） */
export const BLUR_RADIUS_METERS = 1000;

/** 範囲内にある最近1週間の投稿 */
export async function listMapPosts(req: AuthorizedRequest, bounds: MapBounds): Promise<Post[]> {
  const params = new URLSearchParams({
    min_lat: String(bounds.minLat),
    max_lat: String(bounds.maxLat),
    min_lng: String(bounds.minLng),
    max_lng: String(bounds.maxLng),
  });
  return (await req<{ posts: Post[] }>(`/map/posts?${params.toString()}`)).posts;
}

function wrapLongitude(lng: number): number {
  return ((((lng + 180) % 360) + 360) % 360) - 180;
}

export function regionToBounds(region: MapRegion): MapBounds {
  const wholeWorld = region.longitudeDelta >= 360;
  return {
    minLat: Math.max(-90, region.latitude - region.latitudeDelta / 2),
    maxLat: Math.min(90, region.latitude + region.latitudeDelta / 2),
    minLng: wholeWorld ? -180 : wrapLongitude(region.longitude - region.longitudeDelta / 2),
    maxLng: wholeWorld ? 180 : wrapLongitude(region.longitude + region.longitudeDelta / 2),
  };
}

/** 地図のピン1つ分 */
export interface MapPin {
  key: string;
  latitude: number;
  longitude: number;
  approximate: boolean;
  /** 新しい順 */
  posts: Post[];
}

/** 同じ人が同じ場所（約100m以内）から投稿したものは、重なって押せなくなるので1つのピンにまとめる */
export function toPins(posts: Post[]): MapPin[] {
  const pins = new Map<string, MapPin>();
  for (const post of posts) {
    const at = post.map_location;
    if (!at) continue;
    const key = [post.author.id, at.latitude.toFixed(3), at.longitude.toFixed(3), at.approximate].join('|');
    const pin = pins.get(key);
    if (pin) {
      pin.posts.push(post);
    } else {
      pins.set(key, { key, ...at, posts: [post] });
    }
  }
  return [...pins.values()];
}
