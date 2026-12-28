package geo

import (
	"fmt"
	"math"
	"testing"
)

func meters(lat1, lng1, lat2, lng2 float64) float64 {
	const r = 6_371_000
	rad := math.Pi / 180
	dLat, dLng := (lat2-lat1)*rad, (lng2-lng1)*rad
	a := math.Pow(math.Sin(dLat/2), 2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Pow(math.Sin(dLng/2), 2)
	return 2 * r * math.Asin(math.Sqrt(a))
}

func TestBlur_StaysWithinRadiusAndSpreads(t *testing.T) {
	b := NewBlurrer([]byte("secret"))
	var far int
	for i := range 2000 {
		lat, lng := b.Blur(fmt.Sprintf("user-%d", i), 35.6812, 139.7671)
		d := meters(35.6812, 139.7671, lat, lng)
		if d > BlurRadiusMeters*1.01 {
			t.Fatalf("moved %.0fm, want at most 1km", d)
		}
		if d > 500 {
			far++
		}
	}
	// 円の中で一様なら、4分の3は500mより遠くなる
	if far < 1400 || far > 1600 {
		t.Fatalf("offsets are not uniform in the circle: %d of 2000 beyond 500m", far)
	}
}

// 同じ場所から何度投稿しても、平均で元の位置に近づかない
func TestBlur_SamePlaceKeepsSameOffset(t *testing.T) {
	b := NewBlurrer([]byte("secret"))
	lat1, lng1 := b.Blur("u1", 35.6812, 139.7671)
	lat2, lng2 := b.Blur("u1", 35.6813, 139.7672) // GPSの揺れ
	if d := meters(lat1, lng1, lat2, lng2); d > 30 {
		t.Fatalf("same place moved by %.0fm between posts", d)
	}
	lat3, lng3 := b.Blur("u2", 35.6812, 139.7671)
	if lat1 == lat3 && lng1 == lng3 {
		t.Fatal("different users should not share an offset")
	}
	lat4, lng4 := NewBlurrer([]byte("other")).Blur("u1", 35.6812, 139.7671)
	if lat1 == lat4 && lng1 == lng4 {
		t.Fatal("offset should depend on the secret")
	}
}

func TestBlur_WrapsAndClamps(t *testing.T) {
	b := NewBlurrer([]byte("secret"))
	for i := range 200 {
		for _, p := range [][2]float64{{0, 179.9999}, {0, -179.9999}, {89.9999, 10}, {-90, 180}} {
			lat, lng := b.Blur(fmt.Sprint(i), p[0], p[1])
			if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
				t.Fatalf("out of range: %f, %f", lat, lng)
			}
		}
	}
}
