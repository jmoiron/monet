// Package orient turns images the way their EXIF orientation says to.
package orient

import (
	"bytes"
	"image"

	"github.com/rwcarlsen/goexif/exif"
)

// Of is the EXIF orientation of an image file's bytes; 1 when it has none.
func Of(data []byte) int {
	x, err := exif.Decode(bytes.NewReader(data))
	if err != nil || x == nil {
		return 1
	}
	if t, err := x.Get(exif.Orientation); err == nil {
		if v, err := t.Int(0); err == nil && v >= 1 && v <= 8 {
			return v
		}
	}
	return 1
}

// Apply turns img so that it is shown the right way up, given its EXIF
// orientation (the numbers are those of the spec).
func Apply(img image.Image, o int) image.Image {
	if o < 2 || o > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if o >= 5 {
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var nx, ny int
			switch o {
			case 2: // mirrored
				nx, ny = w-1-x, y
			case 3: // upside down
				nx, ny = w-1-x, h-1-y
			case 4: // flipped
				nx, ny = x, h-1-y
			case 5: // transposed
				nx, ny = y, x
			case 6: // a quarter turn clockwise
				nx, ny = h-1-y, x
			case 7: // transversed
				nx, ny = h-1-y, w-1-x
			case 8: // a quarter turn counterclockwise
				nx, ny = y, w-1-x
			}
			dst.Set(nx, ny, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
