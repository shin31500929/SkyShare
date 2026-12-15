package sky

import (
	"sort"
	"time"
)

// Slot は投稿の時間帯
type Slot string

const (
	SlotMorning Slot = "morning" // 早朝：日の出の前後15分
	SlotDay     Slot = "day"     // 昼：7時〜16時のランダムな時刻から2時間
	SlotEvening Slot = "evening" // 夕方：日の入りの前後15分
	SlotNight   Slot = "night"   // 夜：20時〜翌3時のランダムな時刻から2時間
)

// AllSlots は1日の中の並び順
var AllSlots = []Slot{SlotMorning, SlotDay, SlotEvening, SlotNight}

// SunWindowHalfWidth は日の出・日の入りから前後に投稿できる幅
const SunWindowHalfWidth = 15 * time.Minute

// RandomWindowLength は昼・夜のランダムな時刻（通知の時刻）から投稿できる長さ
const RandomWindowLength = 2 * time.Hour

// DefaultTimeZone は端末のタイムゾーンが分からないときに使う
const DefaultTimeZone = "Asia/Tokyo"

// Window は1つの時間帯の投稿できる時間 [Start, End)
type Window struct {
	Slot  Slot
	Date  string // その時間帯が属する日（現地の日付 YYYY-MM-DD）
	Start time.Time
	End   time.Time

	sun bool // 日の出・日の入りで決まる枠（ランダムな枠より優先する）
}

// IsSunBased は日の出・日の入りで決まる枠か（昼・夜はランダムな時刻）
func (w Window) IsSunBased() bool {
	return w.sun
}

// Contains は t がこの時間帯の中か
func (w Window) Contains(t time.Time) bool {
	return !t.Before(w.Start) && t.Before(w.End)
}

// Location は撮影地（無ければ nil）
type Location struct {
	Latitude  float64
	Longitude float64
}

// Resolution は時刻 t の時間帯の判定結果
type Resolution struct {
	Current *Window // どの時間帯にも入らなければ nil
	Next    *Window // t より後に始まる最初の時間帯
	// 撮影地のその日の日の出・日の入り（位置情報が無い・白夜/極夜なら nil）
	Sunrise *time.Time
	Sunset  *time.Time
}

// Resolve は時刻 t・撮影地・現地のタイムゾーンから時間帯を判定する。
// 昼・夜の始まりは schedule が決める（その日のランダムな時刻）。
// 位置情報が無いときは日の出・日の入りが分からないので、昼と夜の枠だけになる
func Resolve(t time.Time, loc *Location, tz *time.Location, schedule *Schedule) Resolution {
	if tz == nil {
		tz, _ = time.LoadLocation(DefaultTimeZone)
	}
	local := t.In(tz)
	windows, suns := buildWindows(local, loc, tz, schedule)

	var res Resolution
	for i := range windows {
		w := windows[i]
		if !w.Contains(t) {
			continue
		}
		// 日の出・日の入りの枠が昼・夜と重なるときは、日の出・日の入りを優先する
		if res.Current == nil || (w.sun && !res.Current.sun) {
			res.Current = &w
		}
	}
	for i := range windows {
		if windows[i].Start.After(t) {
			w := windows[i]
			res.Next = &w
			break
		}
	}

	date := local.Format("2006-01-02")
	if res.Current != nil {
		date = res.Current.Date
	}
	if sun, ok := suns[date]; ok && sun.HasRiseSet {
		res.Sunrise, res.Sunset = &sun.Sunrise, &sun.Sunset
	}
	return res
}

// WindowsAround は時刻 t の現地の前日・当日・翌日の時間帯を、始まる順に返す（通知の予約に使う）
func WindowsAround(t time.Time, loc *Location, tz *time.Location, schedule *Schedule) []Window {
	if tz == nil {
		tz, _ = time.LoadLocation(DefaultTimeZone)
	}
	windows, _ := buildWindows(t.In(tz), loc, tz, schedule)
	return windows
}

func buildWindows(local time.Time, loc *Location, tz *time.Location, schedule *Schedule) ([]Window, map[string]SunDay) {

	var windows []Window
	suns := map[string]SunDay{}
	for d := -1; d <= 1; d++ {
		y, m, dd := local.AddDate(0, 0, d).Date()
		midnight := time.Date(y, m, dd, 0, 0, 0, 0, tz)
		date := midnight.Format("2006-01-02")

		for _, slot := range []Slot{SlotDay, SlotNight} {
			start := addClock(midnight, schedule.Offset(date, slot))
			windows = append(windows, Window{
				Slot:  slot,
				Date:  date,
				Start: start,
				End:   start.Add(RandomWindowLength),
			})
		}

		if loc == nil {
			continue
		}
		noon := addClock(midnight, 12*time.Hour)
		sun := SunDayAt(noon, loc.Latitude, loc.Longitude)
		suns[date] = sun
		if !sun.HasRiseSet {
			continue // 白夜・極夜
		}
		windows = append(windows,
			sunWindow(SlotMorning, date, sun.Sunrise),
			sunWindow(SlotEvening, date, sun.Sunset),
		)
	}

	sort.SliceStable(windows, func(i, j int) bool { return windows[i].Start.Before(windows[j].Start) })

	return windows, suns
}

func sunWindow(s Slot, date string, center time.Time) Window {
	center = center.UTC().Truncate(time.Second)
	return Window{
		Slot:  s,
		Date:  date,
		Start: center.Add(-SunWindowHalfWidth),
		End:   center.Add(SunWindowHalfWidth),
		sun:   true,
	}
}

// addClock は現地の0時に時刻を足す（夏時間の切り替え日でも壁時計の時刻にする。24時以降は翌日）
func addClock(midnight time.Time, d time.Duration) time.Time {
	h := int(d / time.Hour)
	m := int((d % time.Hour) / time.Minute)
	return time.Date(midnight.Year(), midnight.Month(), midnight.Day(), h, m, 0, 0, midnight.Location()).UTC()
}
