import { TimeSlot } from '../../features/sky-capture/types/capture';

/**
 * ローカルタイムゾーン基準の時間帯判定例
 * ※ 厳密な日出・日没やユーザー設定のタイムゾーンに合わせる場合は拡張してください
 */
export function resolveTimeSlot(date: Date): TimeSlot {
  const hour = date.getHours();
  if (hour >= 5 && hour < 10) return 'morning';
  if (hour >= 10 && hour < 16) return 'day';
  if (hour >= 16 && hour < 19) return 'evening';
  return 'night';
}