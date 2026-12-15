// 時間帯と天気の表示（ラベル・絵文字）

import type { TimeSlot } from './types';

export const TIME_SLOT_LABELS: Record<TimeSlot, { label: string; emoji: string; rule: string }> = {
  morning: { label: '早朝', emoji: '🌅', rule: '日の出の前後15分' },
  day: { label: '昼', emoji: '☀️', rule: '7時〜16時のどこかで通知、そこから2時間' },
  evening: { label: '夕方', emoji: '🌇', rule: '日の入りの前後15分' },
  night: { label: '夜', emoji: '🌙', rule: '20時〜翌3時のどこかで通知、そこから2時間' },
};

/** WMO天気コード → 表示（https://open-meteo.com/en/docs の WMO Weather interpretation codes） */
export function weatherLabel(code: number): { label: string; emoji: string } {
  if (code === 0) return { label: '快晴', emoji: '☀️' };
  if (code === 1) return { label: '晴れ', emoji: '🌤️' };
  if (code === 2) return { label: '晴れ時々曇り', emoji: '⛅' };
  if (code === 3) return { label: '曇り', emoji: '☁️' };
  if (code === 45 || code === 48) return { label: '霧', emoji: '🌫️' };
  if (code >= 51 && code <= 57) return { label: '霧雨', emoji: '🌦️' };
  if (code >= 61 && code <= 67) return { label: '雨', emoji: '🌧️' };
  if (code >= 71 && code <= 77) return { label: '雪', emoji: '🌨️' };
  if (code >= 80 && code <= 82) return { label: 'にわか雨', emoji: '🌦️' };
  if (code === 85 || code === 86) return { label: 'にわか雪', emoji: '🌨️' };
  if (code >= 95) return { label: '雷雨', emoji: '⛈️' };
  return { label: '不明', emoji: '🌈' };
}

/** 時刻を「16:29」の形にする。timeZone を渡すとその地域の時刻（撮影地の日の出など）、無ければ端末の時刻 */
export function formatClock(iso: string, timeZone?: string | null): string {
  const d = new Date(iso);
  if (timeZone) {
    try {
      return new Intl.DateTimeFormat('ja-JP', { hour: 'numeric', minute: '2-digit', timeZone }).format(d);
    } catch {
      // 知らないタイムゾーンなら端末の時刻で表示する
    }
  }
  return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`;
}
