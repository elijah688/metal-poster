package web_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

// picture returns a w×h grey picture as a JPEG or a PNG.
func picture(t *testing.T, w, h int, mime string) poster.Image {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.Gray{0x40}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	var err error
	if mime == "image/jpeg" {
		err = jpeg.Encode(&buf, img, nil)
	} else {
		err = png.Encode(&buf, img)
	}
	if err != nil {
		t.Fatal(err)
	}
	return poster.Image{MIMEType: mime, Data: buf.Bytes()}
}

func pngSize(t *testing.T, name string, img poster.Image) image.Point {
	t.Helper()
	if img.MIMEType != "image/png" {
		t.Fatalf("%s MIME type = %q, want image/png", name, img.MIMEType)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil {
		t.Fatalf("%s is not a PNG: %v", name, err)
	}
	return image.Pt(cfg.Width, cfg.Height)
}

func TestGenerateCropsTheImagesToTheLayout(t *testing.T) {
	fake := gemini.NewFake()
	// Odd sizes, as Gemini can return them: a wide JPEG for the Band Photo
	// and a tall PNG for the Album Cover.
	fake.SetBandPhoto(picture(t, 1500, 1200, "image/jpeg"))
	fake.SetAlbumCover(picture(t, 700, 1000, "image/png"))
	srv := newServer(t, fake)

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	// The Band Photo fills the 2:3 Poster; the Album Cover is the round
	// 1:1 label of the Platinum Disc.
	if got, want := pngSize(t, "Band Photo", p.BandPhoto), image.Pt(800, 1200); got != want {
		t.Errorf("Band Photo size = %v, want %v (2:3)", got, want)
	}
	if got, want := pngSize(t, "Album Cover", p.AlbumCover), image.Pt(700, 700); got != want {
		t.Errorf("Album Cover size = %v, want %v (1:1)", got, want)
	}
}
