// 1日の4枠（早朝・昼・夕方・夜）の空（GET /users/:id/sky-days）と日付の計算

import type { AuthorizedRequest } from '../auth/AuthProvider';
import type { TimeSlot } from '../posts/types';

export interface SkySlot {
  slot: TimeSlot;
  post_id: string;
  image_url: string;
  color: string | null;
}

/** 投稿があった日だけ返る */
export interface SkyDay {
  date: string;
  slots: SkySlot[];
}

export const SLOT_ORDER: TimeSlot[] = ['morning', 'day', 'evening', 'night'];

export async function listSkyDays(req: AuthorizedRequest, userId: string, from: string, to: string): Promise<SkyDay[]> {
  const params = new URLSearchParams({ from, to });
  const res = await req<{ days: SkyDay[] }>(`/users/${encodeURIComponent(userId)}/sky-days?${params.toString()}`);
  return res.days;
}

/** Date → YYYY-MM-DD（端末の日付） */
export function toDateString(d: Date): string {
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

/** YYYY-MM-DD → Date。形が違えば null */
export function parseDate(value: string | undefined): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value ?? '');
  if (!m) return null;
  const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
  return toDateString(d) === value ? d : null;
}

/** 「今日」の空の日付。夜の枠は日付をまたぐので、4時までは前の日として扱う */
export function skyToday(now: Date = new Date()): Date {
  const d = new Date(now.getFullYear(), now.getMonth(), now.getDate());
  if (now.getHours() < 4) d.setDate(d.getDate() - 1);
  return d;
}

export function oneYearBefore(d: Date): Date {
  return new Date(d.getFullYear() - 1, d.getMonth(), d.getDate());
}

const WEEKDAYS = ['日', '月', '火', '水', '木', '金', '土'];

/** 「12月28日（月）」。今年でなければ年も付ける */
export function formatDay(d: Date, now: Date = new Date()): string {
  const day = `${d.getMonth() + 1}月${d.getDate()}日（${WEEKDAYS[d.getDay()]}）`;
  return d.getFullYear() === now.getFullYear() ? day : `${d.getFullYear()}年${day}`;
}
