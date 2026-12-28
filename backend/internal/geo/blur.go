// Package geo は地図に出す位置をぼかす
package geo

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	// BlurRadiusMeters は撮影地からずらす最大の距離
	BlurRadiusMeters = 1000.0

	metersPerDegree = 111_320.0
	// ずれを共有する区画の大きさ（約1km）
	cellDegrees = 0.01
)

// Blurrer は撮影地を半径1km以内でずらす。
//
// 投稿ごとに乱数でずらすと、自宅など同じ場所からの投稿を平均して元の位置を割り出せてしまう。
// そのため、同じユーザーが同じ区画から投稿したときは、いつも同じだけずらす。
type Blurrer struct {
	secret []byte
}

func NewBlurrer(secret []byte) *Blurrer {
	return &Blurrer{secret: secret}
}

// Blur は撮影地を、円の中で一様になるようにずらした位置を返す
func (b *Blurrer) Blur(userID string, lat, lng float64) (float64, float64) {
	mac := hmac.New(sha256.New, b.secret)
	fmt.Fprintf(mac, "%s|%d|%d", userID, int(math.Floor(lat/cellDegrees)), int(math.Floor(lng/cellDegrees)))
	sum := mac.Sum(nil)

	angle := 2 * math.Pi * unit(sum[0:8])
	distance := BlurRadiusMeters * math.Sqrt(unit(sum[8:16]))

	outLat := lat + distance*math.Sin(angle)/metersPerDegree
	// 極の近くでは経度1度が短くなりすぎるので、下限を付ける
	lngScale := math.Max(math.Cos(lat*math.Pi/180), 0.01)
	outLng := lng + distance*math.Cos(angle)/(metersPerDegree*lngScale)

	outLat = math.Max(-90, math.Min(90, outLat))
	if outLng > 180 {
		outLng -= 360
	} else if outLng < -180 {
		outLng += 360
	}
	return outLat, outLng
}

// unit は8バイトを [0, 1) の数にする
func unit(b []byte) float64 {
	return float64(binary.BigEndian.Uint64(b)>>11) / (1 << 53)
}
