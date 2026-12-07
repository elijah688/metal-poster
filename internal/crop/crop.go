// Package crop fits a generated picture to the shape that the layout needs.
// Gemini does not always return the exact size it is asked for.
package crop

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // Gemini can return JPEG.
	"image/png"

	"github.com/elijah688/metal-poster/internal/poster"
)

// Fit decodes a JPEG or PNG picture, cuts the largest w:h box from its
// centre, and returns that box as a PNG. The ratio is exact, so a few edge
// pixels can go even when the picture is close to the right shape.
func Fit(img poster.Image, w, h int) (poster.Image, error) {
	src, _, err := image.Decode(bytes.NewReader(img.Data))
	if err != nil {
		return poster.Image{}, fmt.Errorf("read the %s picture: %w", img.MIMEType, err)
	}

	b := src.Bounds()
	k := min(b.Dx()/w, b.Dy()/h)
	if k == 0 {
		return poster.Image{}, fmt.Errorf("the picture is %dx%d, too small for %d:%d", b.Dx(), b.Dy(), w, h)
	}
	size := image.Pt(w*k, h*k)
	corner := b.Min.Add(b.Size().Sub(size).Div(2))

	out := image.NewRGBA(image.Rectangle{Max: size})
	draw.Draw(out, out.Bounds(), src, corner, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return poster.Image{}, err
	}
	return poster.Image{MIMEType: "image/png", Data: buf.Bytes()}, nil
}
