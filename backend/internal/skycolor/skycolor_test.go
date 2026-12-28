package skycolor

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strconv"
	"testing"
)

var (
	blue   = color.RGBA{60, 140, 220, 255}
	orange = color.RGBA{242, 120, 75, 255}
	gray   = color.RGBA{120, 120, 120, 255}
)

// 上から ratio までを top、残りを bottom で塗る
func paint(w, h int, ratio float64, top, bottom color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := bottom
			if float64(y) < float64(h)*ratio {
				c = top
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertNear(t *testing.T, got string, want color.RGBA) {
	t.Helper()
	v, err := strconv.ParseUint(got[1:], 16, 32)
	if err != nil || len(got) != 7 {
		t.Fatalf("bad color %q", got)
	}
	for i, w := range []uint8{want.R, want.G, want.B} {
		c := int(v>>(16-8*i)) & 0xFF
		if c-int(w) > 6 || int(w)-c > 6 {
			t.Fatalf("got %s, want near %v", got, want)
		}
	}
}

func TestExtract(t *testing.T) {
	for name, tt := range map[string]struct {
		img  image.Image
		want color.RGBA
	}{
		"single color":                     {paint(30, 40, 1, orange, orange), orange},
		"smaller than the grid":            {paint(1, 1, 1, blue, blue), blue},
		"sky above a larger gray building": {paint(200, 200, 0.35, blue, gray), blue},
		"sky above equally vivid ground":   {paint(200, 200, 0.5, blue, orange), blue},
		"night":                            {paint(50, 50, 1, color.RGBA{6, 10, 24, 255}, gray), color.RGBA{6, 10, 24, 255}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Extract(encodePNG(t, tt.img))
			if err != nil {
				t.Fatal(err)
			}
			assertNear(t, got, tt.want)
		})
	}
}

// 横向きに保存された縦写真でも、表示したときの上側（空）を優先する
func TestExtract_UsesJPEGOrientation(t *testing.T) {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 160, 160))
	for y := range 160 {
		for x := range 160 {
			if x < 80 {
				img.Set(x, y, blue)
			} else {
				img.Set(x, y, orange)
			}
		}
	}
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	withOrientation := func(o uint16) []byte {
		exif := []byte("Exif\x00\x00MM\x00\x2A\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01")
		exif = binary.BigEndian.AppendUint16(exif, o)
		exif = append(exif, 0, 0, 0, 0, 0, 0)
		out := []byte{0xFF, 0xD8, 0xFF, 0xE1}
		out = binary.BigEndian.AppendUint16(out, uint16(len(exif)+2))
		return append(append(out, exif...), buf.Bytes()[2:]...)
	}
	for o, want := range map[uint16]color.RGBA{6: blue, 8: orange} {
		got, err := Extract(withOrientation(o))
		if err != nil {
			t.Fatal(err)
		}
		assertNear(t, got, want)
	}
}

func TestExtract_RejectsBadImages(t *testing.T) {
	if _, err := Extract([]byte("not an image")); err == nil {
		t.Fatal("expected an error")
	}
	huge := encodePNG(t, paint(1, 1, 1, blue, blue))
	binary.BigEndian.PutUint32(huge[16:], 60000)
	binary.BigEndian.PutUint32(huge[20:], 60000)
	// ヘッダーのCRCも直して、寸法だけが巨大な画像にする
	binary.BigEndian.PutUint32(huge[29:], crc32.ChecksumIEEE(huge[12:29]))
	if _, err := Extract(huge); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("got %v", err)
	}
	if _, err := Extract(encodePNG(t, image.NewNRGBA(image.Rect(0, 0, 4, 4)))); err == nil {
		t.Fatal("a transparent image has no color")
	}
}
