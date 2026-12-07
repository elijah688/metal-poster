package crop_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/elijah688/metal-poster/internal/crop"
	"github.com/elijah688/metal-poster/internal/poster"
)

var (
	red   = color.RGBA{0xff, 0, 0, 0xff}
	green = color.RGBA{0, 0xff, 0, 0xff}
)

// framed returns a w×h picture that is green inside the centre box and red
// outside it.
func framed(w, h int, centre image.Rectangle) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := red
			if (image.Point{x, y}).In(centre) {
				c = green
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func encodePNG(t *testing.T, img image.Image) poster.Image {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return poster.Image{MIMEType: "image/png", Data: buf.Bytes()}
}

func encodeJPEG(t *testing.T, img image.Image) poster.Image {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	return poster.Image{MIMEType: "image/jpeg", Data: buf.Bytes()}
}

func decodePNG(t *testing.T, img poster.Image) image.Image {
	t.Helper()
	if img.MIMEType != "image/png" {
		t.Fatalf("MIME type = %q, want image/png", img.MIMEType)
	}
	out, err := png.Decode(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatalf("the result is not a PNG: %v", err)
	}
	return out
}

// isGreen allows for JPEG noise.
func isGreen(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r < 0x4000 && g > 0xc000 && b < 0x4000
}

func checkCornersGreen(t *testing.T, img image.Image) {
	t.Helper()
	b := img.Bounds()
	for _, p := range []image.Point{b.Min, {b.Max.X - 1, b.Min.Y}, {b.Min.X, b.Max.Y - 1}, b.Max.Sub(image.Pt(1, 1))} {
		if c := img.At(p.X, p.Y); !isGreen(c) {
			t.Errorf("corner %v = %v, want green: the crop is not centred", p, c)
		}
	}
}

func TestFitCentreCropsAWidePictureToTwoByThree(t *testing.T) {
	// 1500×1200 at 2:3 keeps the middle 800×1200.
	in := encodePNG(t, framed(1500, 1200, image.Rect(350, 0, 1150, 1200)))

	out, err := crop.Fit(in, 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	img := decodePNG(t, out)
	if got, want := img.Bounds().Size(), image.Pt(800, 1200); got != want {
		t.Fatalf("size = %v, want %v", got, want)
	}
	checkCornersGreen(t, img)
}

func TestFitCentreCropsATallJPEGToSquare(t *testing.T) {
	// 600×1000 at 1:1 keeps rows 200–800. JPEG blurs edges, so the green
	// box is a little bigger than the crop.
	in := encodeJPEG(t, framed(600, 1000, image.Rect(0, 192, 600, 808)))

	out, err := crop.Fit(in, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	img := decodePNG(t, out)
	if got, want := img.Bounds().Size(), image.Pt(600, 600); got != want {
		t.Fatalf("size = %v, want %v", got, want)
	}
	checkCornersGreen(t, img)
}

func TestFitKeepsTheExactRatioForOddSizes(t *testing.T) {
	// 1000×1000 has no exact 2:3 crop of full height; 666×999 is the largest.
	in := encodePNG(t, framed(1000, 1000, image.Rect(0, 0, 1000, 1000)))

	out, err := crop.Fit(in, 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := decodePNG(t, out).Bounds().Size(), image.Pt(666, 999); got != want {
		t.Errorf("size = %v, want %v", got, want)
	}
}

func TestFitLeavesARightShapedPictureWhole(t *testing.T) {
	in := encodePNG(t, framed(64, 64, image.Rect(0, 0, 64, 64)))

	out, err := crop.Fit(in, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := decodePNG(t, out).Bounds().Size(), image.Pt(64, 64); got != want {
		t.Errorf("size = %v, want %v", got, want)
	}
}

func TestFitRejectsBytesThatAreNotAPicture(t *testing.T) {
	_, err := crop.Fit(poster.Image{MIMEType: "image/png", Data: []byte("not a picture")}, 1, 1)
	if err == nil {
		t.Error("Fit returned no error for bytes that are not a picture")
	}
}
