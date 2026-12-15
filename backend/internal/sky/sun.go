// Package sky は空の投稿に付ける「時間帯」と、その元になる日の出・日の入りを扱う
package sky

import (
	"math"
	"time"
)

const (
	j2000        = 2451545.0 // 2000-01-01 12:00 UTC のユリウス日
	unixEpochJD  = 2440587.5 // 1970-01-01 00:00 UTC のユリウス日
	secondsInDay = 86400.0
	deg          = math.Pi / 180
)

// SunDay は1日分（太陽が南中する日）の太陽の時刻
type SunDay struct {
	Transit time.Time // 南中（太陽がいちばん高くなる時刻）
	// 白夜・極夜で日の出・日の入りが無い日は HasRiseSet=false
	HasRiseSet bool
	Sunrise    time.Time
	Sunset     time.Time
}

func toJulian(t time.Time) float64 {
	return float64(t.UnixNano())/1e9/secondsInDay + unixEpochJD
}

func fromJulian(jd float64) time.Time {
	sec := (jd - unixEpochJD) * secondsInDay
	return time.Unix(0, int64(sec*1e9)).UTC()
}

// solarDayNumber は時刻 t にいちばん近い南中の「日番号」（J2000からの日数）を返す
func solarDayNumber(t time.Time, longitude float64) int {
	return int(math.Round(toJulian(t) - j2000 + longitude/360))
}

// sunDay は日番号 n の日の出・南中・日の入りを計算する（日の出方程式。誤差は1〜2分程度）
// 緯度・経度は度（東経・北緯が正）
func sunDay(n int, latitude, longitude float64) SunDay {
	jStar := float64(n) - longitude/360
	m := math.Mod(357.5291+0.98560028*jStar, 360)
	mRad := m * deg
	c := 1.9148*math.Sin(mRad) + 0.0200*math.Sin(2*mRad) + 0.0003*math.Sin(3*mRad)
	lambda := math.Mod(m+c+180+102.9372, 360) * deg
	jTransit := j2000 + jStar + 0.0053*math.Sin(mRad) - 0.0069*math.Sin(2*lambda)

	sinDecl := math.Sin(lambda) * math.Sin(23.4397*deg)
	cosDecl := math.Cos(math.Asin(sinDecl))
	lat := latitude * deg
	cosOmega := (math.Sin(-0.833*deg) - math.Sin(lat)*sinDecl) / (math.Cos(lat) * cosDecl)

	day := SunDay{Transit: fromJulian(jTransit)}
	if cosOmega < -1 || cosOmega > 1 {
		return day // 白夜（沈まない）・極夜（昇らない）
	}
	omega := math.Acos(cosOmega) / deg
	day.HasRiseSet = true
	day.Sunrise = fromJulian(jTransit - omega/360)
	day.Sunset = fromJulian(jTransit + omega/360)
	return day
}

// SunDayAt は時刻 t にいちばん近い南中を含む日の太陽の時刻を返す
func SunDayAt(t time.Time, latitude, longitude float64) SunDay {
	return sunDay(solarDayNumber(t, longitude), latitude, longitude)
}
