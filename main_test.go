package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"reflect"
	"testing"
)

func decodeGIF(t *testing.T, frames []*image.Paletted, width, height int) image.Image {
	t.Helper()
	delays := make([]int, len(frames))
	var encoded bytes.Buffer
	err := gif.EncodeAll(&encoded, &gif.GIF{
		Image: frames,
		Delay: delays,
		Config: image.Config{
			ColorModel: frames[0].Palette,
			Width:      width,
			Height:     height,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	img, _, err := image.Decode(&encoded)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestSetImageUsesGIFFrameBounds(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	frame := image.NewPaletted(image.Rect(2, 3, 12, 14), palette)
	frame.SetColorIndex(2, 3, 1)
	frame.SetColorIndex(11, 13, 1)

	img := decodeGIF(t, []*image.Paletted{frame}, 12, 14)

	var message Message
	if err := message.SetImage(img); err != nil {
		t.Fatal(err)
	}
	want := [][11]byte{{0: 0x80}, {10: 0x40}}
	if !reflect.DeepEqual(message.Columns, want) {
		t.Fatalf("SetImage() columns = %v, want %v", message.Columns, want)
	}
}

func TestSetImageHandlesOriginWidthsAndMultiFrameFirstFrame(t *testing.T) {
	palette := color.Palette{color.Black, color.White}

	tests := []struct {
		name string
		img  func(t *testing.T) image.Image
		want [][11]byte
	}{
		{
			name: "zero-origin grayscale image",
			img: func(t *testing.T) image.Image {
				g := image.NewGray(image.Rect(0, 0, 10, 11))
				g.SetGray(0, 0, color.Gray{Y: 255})
				g.SetGray(9, 10, color.Gray{Y: 255})
				return g
			},
			want: [][11]byte{{0: 0x80}, {10: 0x40}},
		},
		{
			name: "non-zero-origin sub-image ignores outer pixels",
			img: func(t *testing.T) image.Image {
				canvas := image.NewGray(image.Rect(0, 0, 20, 20))
				canvas.SetGray(0, 0, color.Gray{Y: 255})   // outside sub-rect
				canvas.SetGray(5, 4, color.Gray{Y: 255})   // sub-rect (0, 0)
				canvas.SetGray(14, 14, color.Gray{Y: 255}) // sub-rect (9, 10)
				return canvas.SubImage(image.Rect(5, 4, 15, 15))
			},
			want: [][11]byte{{0: 0x80}, {10: 0x40}},
		},
		{
			name: "narrow zero-origin image preserves trailing zero bits",
			img: func(t *testing.T) image.Image {
				g := image.NewGray(image.Rect(0, 0, 3, 11))
				g.SetGray(0, 0, color.Gray{Y: 255})
				g.SetGray(2, 0, color.Gray{Y: 255})
				g.SetGray(1, 10, color.Gray{Y: 255})
				return g
			},
			want: [][11]byte{{0: 0xa0, 10: 0x40}},
		},
		{
			name: "narrow non-zero-origin decoded GIF",
			img: func(t *testing.T) image.Image {
				frame := image.NewPaletted(image.Rect(4, 2, 7, 13), palette)
				frame.SetColorIndex(4, 2, 1)
				frame.SetColorIndex(6, 2, 1)
				frame.SetColorIndex(5, 12, 1)
				return decodeGIF(t, []*image.Paletted{frame}, 7, 13)
			},
			want: [][11]byte{{0: 0xa0, 10: 0x40}},
		},
		{
			name: "multi-frame GIF samples first frame relative to its bounds without compositing later frames",
			img: func(t *testing.T) image.Image {
				frame0 := image.NewPaletted(image.Rect(2, 1, 10, 12), palette)
				frame0.SetColorIndex(2, 1, 1)
				frame1 := image.NewPaletted(image.Rect(0, 1, 8, 12), palette)
				frame1.SetColorIndex(7, 11, 1)
				return decodeGIF(t, []*image.Paletted{frame0, frame1}, 12, 14)
			},
			want: [][11]byte{{0: 0x80}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var message Message
			if err := message.SetImage(tc.img(t)); err != nil {
				t.Fatalf("SetImage() unexpected error: %v", err)
			}
			if !reflect.DeepEqual(message.Columns, tc.want) {
				t.Fatalf("SetImage() columns = %v, want %v", message.Columns, tc.want)
			}
		})
	}
}

func TestSetImageRejectsInvalidHeights(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	tests := []struct {
		name string
		img  image.Image
	}{
		{
			name: "too short grayscale",
			img:  image.NewGray(image.Rect(0, 0, 8, 10)),
		},
		{
			name: "too tall grayscale",
			img:  image.NewGray(image.Rect(0, 0, 8, 12)),
		},
		{
			name: "partial GIF dirty-rect frame shorter than 11px inside 11px screen",
			img: func() image.Image {
				frame := image.NewPaletted(image.Rect(0, 2, 8, 7), palette)
				return decodeGIF(t, []*image.Paletted{frame}, 8, 11)
			}(),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var message Message
			err := message.SetImage(tc.img)
			if !errors.Is(err, ErrBadImageSize) {
				t.Fatalf("SetImage() err = %v, want %v", err, ErrBadImageSize)
			}
		})
	}
}
