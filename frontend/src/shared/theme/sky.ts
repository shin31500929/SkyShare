// 時間帯ごとの空の色（上空 → 地平線）
import type { TimeSlot } from '../../features/posts/types';

const SKY: Record<TimeSlot, string[]> = {
  morning: ['#2C4470', '#8580A8', '#EFA38D', '#FBDDB8'],
  day: ['#1F5CA8', '#5B9FDC', '#CBE4F3'],
  evening: ['#272C5B', '#87477A', '#E06C5A', '#F8BC72'],
  night: ['#060A18', '#141E3D', '#3A4B78'],
};

// 白い文字を重ねても読める、上空だけの濃い色
const UPPER_SKY: Record<TimeSlot, [string, string]> = {
  morning: ['#2C4470', '#6F6A92'],
  day: ['#1A4F93', '#2B6DB5'],
  evening: ['#272C5B', '#87477A'],
  night: ['#060A18', '#2C3A63'],
};

/** 写真から色を取り出せなかったときに使う、その時間帯らしい色 */
export const SLOT_COLORS: Record<TimeSlot, string> = {
  morning: '#EFA38D',
  day: '#5B9FDC',
  evening: '#E06C5A',
  night: '#141E3D',
};

export function skyGradient(slot: TimeSlot): string {
  return `linear-gradient(to bottom, ${SKY[slot].join(', ')})`;
}

export function upperSkyGradient(slot: TimeSlot): string {
  return `linear-gradient(to bottom, ${UPPER_SKY[slot].join(', ')})`;
}
