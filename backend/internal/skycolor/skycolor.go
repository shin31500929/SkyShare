// Package skycolor は空の写真から、その空を代表する1色を取り出す。
package skycolor

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"
)

const (
	// 展開すると大きすぎる画像は読まない（メモリを使い切らないように）
	maxPixels = 50_000_000
	// 縦横それぞれ何点を調べるか
	grid = 64
	// 代表色とみなす色の近さ（RGBの距離）
	nearDistance = 48
)

var ErrTooLarge = errors.New("image has too many pixels")

type sample struct{ r, g, b, weight float64 }

// Extract は代表色を #RRGGBB で返す。
// 空は写真の上のほうに写っていることが多いので上ほど重く、灰色の建物より色のある空を優先して数える。
func Extract(data []byte) (string, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to read image: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
		return "", ErrTooLarge
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}
	orientation := 1
	if format == "jpeg" {
		orientation = jpegOrientation(data)
	}

	b := img.Bounds()
	samples := make([]sample, 0, grid*grid)
	// 近い色をまとめて数える（各色8段階）
	var bins [512]sample
	for y := range grid {
		for x := range grid {
			px := b.Min.X + (2*x+1)*b.Dx()/(2*grid)
			py := b.Min.Y + (2*y+1)*b.Dy()/(2*grid)
			r16, g16, b16, a16 := img.At(px, py).RGBA()
			if a16 < 0x8000 {
				continue // 透明な部分
			}
			s := sample{r: float64(r16 >> 8), g: float64(g16 >> 8), b: float64(b16 >> 8)}
			depth := depthFromTop(orientation, float64(x)/(grid-1), float64(y)/(grid-1))
			chroma := (max(s.r, s.g, s.b) - min(s.r, s.g, s.b)) / 255
			s.weight = (1 - 0.8*depth) * (0.25 + chroma)
			samples = append(samples, s)

			bin := &bins[int(s.r)>>5<<6|int(s.g)>>5<<3|int(s.b)>>5]
			bin.r += s.r * s.weight
			bin.g += s.g * s.weight
			bin.b += s.b * s.weight
			bin.weight += s.weight
		}
	}

	best := bins[0]
	for _, bin := range bins[1:] {
		if bin.weight > best.weight {
			best = bin
		}
	}
	if best.weight == 0 {
		return "", errors.New("image is fully transparent")
	}
	cr, cg, cb := best.r/best.weight, best.g/best.weight, best.b/best.weight

	// いちばん多かった色と、その近くの色の平均を代表色にする
	var sum sample
	for _, s := range samples {
		dr, dg, db := s.r-cr, s.g-cg, s.b-cb
		if dr*dr+dg*dg+db*db > nearDistance*nearDistance {
			continue
		}
		sum.r += s.r * s.weight
		sum.g += s.g * s.weight
		sum.b += s.b * s.weight
		sum.weight += s.weight
	}
	if sum.weight == 0 {
		sum = best
	}
	return fmt.Sprintf("#%02X%02X%02X",
		uint8(sum.r/sum.weight+0.5), uint8(sum.g/sum.weight+0.5), uint8(sum.b/sum.weight+0.5)), nil
}

// depthFromTop は、保存された画像の位置（0〜1）が、表示したときに上からどれくらい下か（0〜1）を返す。
// スマホの縦写真は横向きのまま保存され、EXIFの向きで回して表示されることがある。
func depthFromTop(orientation int, x, y float64) float64 {
	switch orientation {
	case 3, 4:
		return 1 - y
	case 5, 6:
		return x
	case 7, 8:
		return 1 - x
	default:
		return y
	}
}

// jpegOrientation は EXIF の Orientation（1〜8）を返す。無ければ 1
func jpegOrientation(data []byte) int {
	for i := 2; i+4 <= len(data) && data[i] == 0xFF; {
		marker, size := data[i+1], int(binary.BigEndian.Uint16(data[i+2:]))
		if marker == 0xDA || size < 2 || i+2+size > len(data) {
			break
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && bytes.HasPrefix(segment, []byte("Exif\x00\x00")) {
			return tiffOrientation(segment[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if tiff[0] == 'I' {
		order = binary.LittleEndian
	}
	offset := int64(order.Uint32(tiff[4:]))
	if offset+2 > int64(len(tiff)) {
		return 1
	}
	entries := tiff[offset+2:]
	for range order.Uint16(tiff[offset:]) {
		if len(entries) < 12 {
			break
		}
		if order.Uint16(entries) == 0x0112 {
			if v := int(order.Uint16(entries[8:])); v >= 1 && v <= 8 {
				return v
			}
			break
		}
		entries = entries[12:]
	}
	return 1
}
