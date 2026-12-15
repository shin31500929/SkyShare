package sky

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"time"
)

// ランダムな時刻を選ぶ範囲（現地の0時からの時間。夜は翌3時まで）
var randomRanges = map[Slot][2]time.Duration{
	SlotDay:   {7 * time.Hour, 16 * time.Hour},
	SlotNight: {20 * time.Hour, 27 * time.Hour},
}

// Schedule は昼・夜の「その日のランダムな時刻」を決める。
// 日付ごとに全員共通で、秘密の鍵から計算するので、サーバーを再起動しても変わらず、事前には分からない
type Schedule struct {
	secret []byte
	fixed  map[Slot]time.Duration
}

// NewFixedSchedule は毎日同じ時刻にする（テスト・動作確認用）
func NewFixedSchedule(day, night time.Duration) *Schedule {
	return &Schedule{fixed: map[Slot]time.Duration{SlotDay: day, SlotNight: night}}
}

func NewSchedule(secret []byte) *Schedule {
	return &Schedule{secret: append([]byte(nil), secret...)}
}

// Offset は date（YYYY-MM-DD）の slot（昼か夜）が始まる時刻を、現地の0時からの時間で返す（分単位）
func (s *Schedule) Offset(date string, slot Slot) time.Duration {
	r, ok := randomRanges[slot]
	if !ok {
		return 0
	}
	if s.fixed != nil {
		return s.fixed[slot]
	}
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(date + "|" + string(slot)))
	n := binary.BigEndian.Uint64(mac.Sum(nil)[:8])
	minutes := uint64((r[1] - r[0]) / time.Minute)
	return r[0] + time.Duration(n%minutes)*time.Minute
}
