package graphics

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
)

func pngData(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestPlanar(t *testing.T) {
	pixels := make([]byte, 32)
	for i := range pixels {
		pixels[i] = byte(i % 16)
	}
	encoded, err := encodePlanar(pixels, 16, 2)
	if err != nil {
		t.Fatal(err)
	}
	wantPlanar := []byte{0x55, 0x55, 0x55, 0x55, 0x33, 0x33, 0x33, 0x33, 0x0f, 0x0f, 0x0f, 0x0f, 0x00, 0xff, 0x00, 0xff}
	if !bytes.Equal(encoded, wantPlanar) {
		t.Fatalf("bitplanes %x, want %x", encoded, wantPlanar)
	}
	decoded, err := decodePlanar(encoded, 16, 2)
	if err != nil || !bytes.Equal(decoded, pixels) {
		t.Fatalf("pixels %v: %v", decoded, err)
	}
	for _, dims := range [][2]int{{0, 1}, {7, 1}, {8, 0}, {-8, 1}, {8, -1}, {1 << 30, 1 << 30}, {8, 65536}, {65528, 65535}} {
		if _, err := encodePlanar(nil, dims[0], dims[1]); err == nil {
			t.Errorf("encode accepted %v", dims)
		}
		if _, err := decodePlanar(nil, dims[0], dims[1]); err == nil {
			t.Errorf("decode accepted %v", dims)
		}
	}
	if _, err := decodePlanar(nil, 8, 1); err == nil {
		t.Fatal("short planar accepted")
	}
	if _, err := encodePlanar(nil, 8, 1); err == nil {
		t.Fatal("short pixels accepted")
	}
	if _, err := encodePlanar([]byte{16, 0, 0, 0, 0, 0, 0, 0}, 8, 1); err == nil {
		t.Fatal("color 16 accepted")
	}
}

func TestPNG(t *testing.T) {
	pixels := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	data := pixelsPNG(pixels, 8, 2)
	decoded, err := pngPixels(data, 8, 2)
	if err != nil || !bytes.Equal(decoded, pixels) {
		t.Fatalf("PNG pixels %v: %v", decoded, err)
	}
	rgb := image.NewNRGBA(image.Rect(0, 0, 8, 2))
	for i, p := range pixels {
		rgb.Set(i%8, i/8, egaPalette[p])
	}
	decoded, err = pngPixels(pngData(t, rgb), 8, 2)
	if err != nil || !bytes.Equal(decoded, pixels) {
		t.Fatalf("RGB pixels %v: %v", decoded, err)
	}
	if _, err := pngPixels(nil, 8, 2); err == nil {
		t.Fatal("invalid PNG accepted")
	}
	if _, err := pngPixels(data, 16, 2); err == nil {
		t.Fatal("wrong dimensions accepted")
	}
	if _, err := pngPixels(data, 8, 3); err == nil {
		t.Fatal("wrong image height accepted")
	}
	rgb.Set(0, 0, color.NRGBA{R: 1, A: 255})
	if _, err := pngPixels(pngData(t, rgb), 8, 2); err == nil {
		t.Fatal("non-EGA RGB accepted")
	}
	rgb.Set(0, 0, color.NRGBA{})
	if _, err := pngPixels(pngData(t, rgb), 8, 2); err == nil {
		t.Fatal("transparency accepted")
	}
	// Image editors may write 256 palette entries with unused black padding.
	palette := append(color.Palette(nil), egaPalette...)
	for len(palette) < 256 {
		palette = append(palette, color.Black)
	}
	paletted := image.NewPaletted(image.Rect(0, 0, 8, 2), palette)
	copy(paletted.Pix, pixels)
	decoded, err = pngPixels(pngData(t, paletted), 8, 2)
	if err != nil || !bytes.Equal(decoded, pixels) {
		t.Fatalf("padded palette %v: %v", decoded, err)
	}
}

func TestPNGAcceptsStandardEGAColors(t *testing.T) {
	standard := color.Palette{
		color.NRGBA{0, 0, 0, 255},
		color.NRGBA{0, 0, 170, 255},
		color.NRGBA{0, 170, 0, 255},
		color.NRGBA{0, 170, 170, 255},
		color.NRGBA{170, 0, 0, 255},
		color.NRGBA{170, 0, 170, 255},
		color.NRGBA{170, 85, 0, 255},
		color.NRGBA{170, 170, 170, 255},
		color.NRGBA{85, 85, 85, 255},
		color.NRGBA{85, 85, 255, 255},
		color.NRGBA{85, 255, 85, 255},
		color.NRGBA{85, 255, 255, 255},
		color.NRGBA{255, 85, 85, 255},
		color.NRGBA{255, 85, 255, 255},
		color.NRGBA{255, 255, 85, 255},
		color.NRGBA{255, 255, 255, 255},
	}
	reversed := append(color.Palette(nil), standard...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	bounds := image.Rect(0, 0, 8, 2)
	for name, img := range map[string]draw.Image{
		"indexed":          image.NewPaletted(bounds, standard),
		"reversed indices": image.NewPaletted(bounds, reversed),
		"truecolor":        image.NewNRGBA(bounds),
		"16-bit truecolor": image.NewNRGBA64(bounds),
	} {
		t.Run(name, func(t *testing.T) {
			for i, entry := range standard {
				img.Set(i%8, i/8, entry)
			}
			got, err := pngPixels(pngData(t, img), 8, 2)
			want := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("standard EGA RGBI colors mapped to %v: %v", got, err)
			}
			planar, err := encodePlanar(got, 8, 2)
			if err != nil || !bytes.Equal(planar, []byte{0x55, 0x55, 0x33, 0x33, 0x0f, 0x0f, 0x00, 0xff}) {
				t.Fatalf("standard EGA changed the native plane order: %x, %v", planar, err)
			}
		})
	}
}

func TestPNGStandardBrightRedIsNativeColor12(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		img.SetNRGBA(x, 0, color.NRGBA{R: 255, G: 85, B: 85, A: 255})
	}
	pixels, err := pngPixels(pngData(t, img), 8, 1)
	if err != nil || !bytes.Equal(pixels, bytes.Repeat([]byte{12}, 8)) {
		t.Fatalf("standard light red must retain native index 12: %v, %v", pixels, err)
	}
	planar, err := encodePlanar(pixels, 8, 1)
	if err != nil || !bytes.Equal(planar, []byte{0, 0, 0xff, 0xff}) {
		t.Fatalf("color 12 must set only planes 2 and 3: %x, %v", planar, err)
	}
}

func TestPNGAcceptsPreviousExportColors(t *testing.T) {
	previous := color.Palette{
		color.NRGBA{0, 0, 0, 255},
		color.NRGBA{0, 0, 168, 255},
		color.NRGBA{0, 168, 0, 255},
		color.NRGBA{0, 168, 168, 255},
		color.NRGBA{168, 0, 0, 255},
		color.NRGBA{168, 0, 168, 255},
		color.NRGBA{168, 84, 0, 255},
		color.NRGBA{168, 168, 168, 255},
		color.NRGBA{84, 84, 84, 255},
		color.NRGBA{84, 84, 255, 255},
		color.NRGBA{84, 255, 84, 255},
		color.NRGBA{84, 255, 255, 255},
		color.NRGBA{255, 84, 21, 255},
		color.NRGBA{255, 84, 255, 255},
		color.NRGBA{255, 255, 84, 255},
		color.NRGBA{255, 255, 255, 255},
	}
	bounds := image.Rect(0, 0, 8, 2)
	for name, img := range map[string]draw.Image{
		"indexed":          image.NewPaletted(bounds, previous),
		"16-bit truecolor": image.NewNRGBA64(bounds),
	} {
		t.Run(name, func(t *testing.T) {
			for i, entry := range previous {
				img.Set(i%8, i/8, entry)
			}
			got, err := pngPixels(pngData(t, img), 8, 2)
			want := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("previous export colors changed native indices: %v, %v", got, err)
			}
		})
	}
}

func TestPNGExportUsesStandardEGAColors(t *testing.T) {
	want := []color.NRGBA{
		{0, 0, 0, 255},
		{0, 0, 170, 255},
		{0, 170, 0, 255},
		{0, 170, 170, 255},
		{170, 0, 0, 255},
		{170, 0, 170, 255},
		{170, 85, 0, 255},
		{170, 170, 170, 255},
		{85, 85, 85, 255},
		{85, 85, 255, 255},
		{85, 255, 85, 255},
		{85, 255, 255, 255},
		{255, 85, 85, 255},
		{255, 85, 255, 255},
		{255, 255, 85, 255},
		{255, 255, 255, 255},
	}
	img, err := png.Decode(bytes.NewReader(pixelsPNG([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, 8, 2)))
	if err != nil {
		t.Fatal(err)
	}
	for i, entry := range want {
		if got := color.NRGBAModel.Convert(img.At(i%8, i/8)); got != entry {
			t.Errorf("export color %d is not standard EGA RGBI: got %v, want %v", i, got, entry)
		}
	}
}

func TestPNGRejectsNearEGAColorsAndTransparency(t *testing.T) {
	for _, entry := range []color.NRGBA{
		{169, 0, 0, 255},
		{170, 84, 0, 255},
		{168, 85, 0, 255},
		{255, 85, 21, 255},
		{255, 84, 85, 255},
		{85, 85, 254, 255},
		{170, 0, 0, 254},
		{255, 85, 85, 128},
		{170, 0, 0, 0},
	} {
		img := image.NewNRGBA(image.Rect(0, 0, 8, 1))
		for x := 0; x < 8; x++ {
			img.SetNRGBA(x, 0, entry)
		}
		if _, err := pngPixels(pngData(t, img), 8, 1); err == nil {
			t.Errorf("accepted non-palette or non-opaque color %v", entry)
		}
	}
}

func TestStem(t *testing.T) {
	if got := stem("Title1.dd2"); got != "title1" {
		t.Fatalf("lowercase extension: %s", got)
	}
}

func minimalPNG(width, height uint32) []byte {
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	chunk := func(kind string, body []byte) {
		data = binary.BigEndian.AppendUint32(data, uint32(len(body)))
		start := len(data)
		data = append(data, kind...)
		data = append(data, body...)
		data = binary.BigEndian.AppendUint32(data, crc32.ChecksumIEEE(data[start:]))
	}
	header := binary.BigEndian.AppendUint32(nil, width)
	header = binary.BigEndian.AppendUint32(header, height)
	header = append(header, 8, 0, 0, 0, 0)
	chunk("IHDR", header)
	chunk("IDAT", []byte{0x78, 0x9c, 0x03, 0, 0, 0, 0, 1})
	chunk("IEND", nil)
	return data
}

func TestPNGRejectsHugeHeaderBeforeDecode(t *testing.T) {
	if _, err := pngPixels(minimalPNG(100000000, 100000000), 8, 2); err == nil {
		t.Fatal("huge PNG accepted")
	}
}

func TestPNGRejectsInvalidPixelsAfterValidConfig(t *testing.T) {
	if _, err := pngPixels(minimalPNG(8, 2), 8, 2); err == nil {
		t.Fatal("truncated PNG pixels accepted")
	}
}
