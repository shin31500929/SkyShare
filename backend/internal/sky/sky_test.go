package sky

import (
	"testing"
	"time"
)

var (
	tokyo   = Location{Latitude: 35.6812, Longitude: 139.7671}
	tromso  = Location{Latitude: 69.6492, Longitude: 18.9553} // 12月は極夜
	jstZone = time.FixedZone("JST", 9*60*60)
)

func jstTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.ParseInLocation("2006-01-02 15:04", s, jstZone)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func near(t *testing.T, name string, got, want time.Time, tol time.Duration) {
	t.Helper()
	if d := got.Sub(want); d < -tol || d > tol {
		t.Errorf("%s = %s, want %s (±%s)", name, got.In(jstZone).Format("15:04"), want.In(jstZone).Format("15:04"), tol)
	}
}

// 国立天文台の暦（東京）と数分以内で一致すること
func TestSunDayAt_Tokyo(t *testing.T) {
	tests := []struct {
		at, sunrise, sunset string
	}{
		{"2026-12-15 12:00", "2026-12-15 06:43", "2026-12-15 16:29"},
		{"2026-06-21 12:00", "2026-06-21 04:25", "2026-06-21 19:00"},
		{"2026-03-20 12:00", "2026-03-20 05:45", "2026-03-20 17:53"},
	}
	for _, tt := range tests {
		day := SunDayAt(jstTime(t, tt.at), tokyo.Latitude, tokyo.Longitude)
		if !day.HasRiseSet {
			t.Fatalf("%s: expected sunrise and sunset", tt.at)
		}
		near(t, tt.at+" sunrise", day.Sunrise, jstTime(t, tt.sunrise), 3*time.Minute)
		near(t, tt.at+" sunset", day.Sunset, jstTime(t, tt.sunset), 3*time.Minute)
	}
}

func TestSunDayAt_PolarNight(t *testing.T) {
	day := SunDayAt(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC), tromso.Latitude, tromso.Longitude)
	if day.HasRiseSet {
		t.Fatalf("Tromsø in December should have no sunrise: %+v", day)
	}
}

// テストでは昼 11:00、夜 22:30 に固定する
var testSchedule = NewFixedSchedule(11*time.Hour, 22*time.Hour+30*time.Minute)

func TestResolve(t *testing.T) {
	// 2026-12-15 東京：日の出 6:43 / 日の入り 16:29、昼 11:00〜13:00、夜 22:30〜0:30
	tests := []struct {
		at       string
		loc      *Location
		want     Slot // "" は時間帯の外
		wantDate string
		wantNext Slot
	}{
		{"2026-12-15 06:20", &tokyo, "", "", SlotMorning},
		{"2026-12-15 06:30", &tokyo, SlotMorning, "2026-12-15", SlotDay},
		{"2026-12-15 06:57", &tokyo, SlotMorning, "2026-12-15", SlotDay},
		{"2026-12-15 10:59", &tokyo, "", "", SlotDay},
		{"2026-12-15 11:00", &tokyo, SlotDay, "2026-12-15", SlotEvening},
		{"2026-12-15 12:59", &tokyo, SlotDay, "2026-12-15", SlotEvening},
		{"2026-12-15 13:00", &tokyo, "", "", SlotEvening},
		{"2026-12-15 16:20", &tokyo, SlotEvening, "2026-12-15", SlotNight},
		{"2026-12-15 22:30", &tokyo, SlotNight, "2026-12-15", SlotMorning},
		{"2026-12-16 00:29", &tokyo, SlotNight, "2026-12-15", SlotMorning}, // 日付をまたいでも前日の夜
		{"2026-12-16 00:30", &tokyo, "", "", SlotMorning},
		// 位置情報なし：昼と夜だけ
		{"2026-12-15 06:40", nil, "", "", SlotDay},
		{"2026-12-15 16:20", nil, "", "", SlotNight},
		{"2026-12-15 23:00", nil, SlotNight, "2026-12-15", SlotDay},
		// 夏：日の出 4:25 / 日の入り 19:00
		{"2026-06-21 04:20", &tokyo, SlotMorning, "2026-06-21", SlotDay},
		{"2026-06-21 18:50", &tokyo, SlotEvening, "2026-06-21", SlotNight},
	}
	for _, tt := range tests {
		t.Run(tt.at, func(t *testing.T) {
			at := jstTime(t, tt.at)
			res := Resolve(at, tt.loc, jstZone, testSchedule)
			if tt.want == "" {
				if res.Current != nil {
					t.Fatalf("expected outside of any slot, got %s", res.Current.Slot)
				}
			} else {
				if res.Current == nil {
					t.Fatalf("expected %s, got none", tt.want)
				}
				if res.Current.Slot != tt.want || res.Current.Date != tt.wantDate {
					t.Fatalf("got %s %s, want %s %s", res.Current.Slot, res.Current.Date, tt.want, tt.wantDate)
				}
				if !res.Current.Contains(at) {
					t.Fatal("current window should contain the time")
				}
			}
			if res.Next == nil || res.Next.Slot != tt.wantNext {
				t.Fatalf("next = %+v, want %s", res.Next, tt.wantNext)
			}
			if (tt.loc != nil) != (res.Sunrise != nil && res.Sunset != nil) {
				t.Fatalf("sunrise/sunset presence mismatch: %v %v", res.Sunrise, res.Sunset)
			}
		})
	}
}

// ランダムな枠が日の出・日の入りと重なったら、日の出・日の入りを優先する
func TestResolve_SunWindowWins(t *testing.T) {
	s := NewFixedSchedule(16*time.Hour, 22*time.Hour) // 昼 16:00〜18:00 は日の入り 16:29 と重なる
	res := Resolve(jstTime(t, "2026-12-15 16:25"), &tokyo, jstZone, s)
	if res.Current == nil || res.Current.Slot != SlotEvening {
		t.Fatalf("expected evening, got %+v", res.Current)
	}
	res = Resolve(jstTime(t, "2026-12-15 16:50"), &tokyo, jstZone, s)
	if res.Current == nil || res.Current.Slot != SlotDay {
		t.Fatalf("expected day, got %+v", res.Current)
	}
}

func TestSchedule_Offset(t *testing.T) {
	s := NewSchedule([]byte("secret-1"))
	other := NewSchedule([]byte("secret-2"))
	differs := false
	for d := 0; d < 60; d++ {
		date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, d).Format("2006-01-02")
		day, night := s.Offset(date, SlotDay), s.Offset(date, SlotNight)
		if day < 7*time.Hour || day >= 16*time.Hour || day%time.Minute != 0 {
			t.Fatalf("%s day offset out of range: %s", date, day)
		}
		if night < 20*time.Hour || night >= 27*time.Hour {
			t.Fatalf("%s night offset out of range: %s", date, night)
		}
		if s.Offset(date, SlotDay) != day {
			t.Fatal("offset must be deterministic")
		}
		if other.Offset(date, SlotDay) != day {
			differs = true
		}
	}
	if !differs {
		t.Fatal("different secrets should give different times")
	}
	if s.Offset("2026-12-15", SlotMorning) != 0 {
		t.Fatal("sun slots have no random offset")
	}
}

func TestResolve_UsesLocalTimeZone(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("tz database not available")
	}
	// ニューヨークの 11:30（東京では 1:30）は昼
	at := time.Date(2026, 12, 15, 11, 30, 0, 0, ny)
	res := Resolve(at, nil, ny, testSchedule)
	if res.Current == nil || res.Current.Slot != SlotDay || res.Current.Date != "2026-12-15" {
		t.Fatalf("got %+v", res.Current)
	}
}

func TestResolve_PolarNightHasNoSunSlots(t *testing.T) {
	oslo, err := time.LoadLocation("Europe/Oslo")
	if err != nil {
		t.Skip("tz database not available")
	}
	res := Resolve(time.Date(2026, 12, 15, 12, 0, 0, 0, oslo), &tromso, oslo, testSchedule)
	if res.Current == nil || res.Current.Slot != SlotDay {
		t.Fatalf("expected day, got %+v", res.Current)
	}
	if res.Sunrise != nil {
		t.Fatal("polar night has no sunrise")
	}
}
