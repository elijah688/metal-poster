package web_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"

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

func TestGenerateMakesTheImagesInParallel(t *testing.T) {
	fake := gemini.NewFake()
	// Each image call waits for the other to start. One after the other,
	// the first call times out and fails.
	fake.WaitForBothImages(2 * time.Second)
	srv := newServer(t, fake)

	resp, _ := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200: the images were not made in parallel", resp.StatusCode)
	}
}

func TestGenerateRetriesTheImagesWhenGeminiIsBusy(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailBandPhoto(gemini.ErrBusy, 2)
	fake.FailAlbumCover(gemini.ErrBusy, 1)
	srv := newFastServer(t, fake)

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if len(p.BandPhoto.Data) == 0 || len(p.AlbumCover.Data) == 0 {
		t.Error("Poster is missing an image")
	}
	if got := fake.BandPhotoCalls(); got != 3 {
		t.Errorf("Gemini got %d Band Photo calls, want 3 (2 busy, then OK)", got)
	}
	if got := fake.AlbumCoverCalls(); got != 2 {
		t.Errorf("Gemini got %d Album Cover calls, want 2 (1 busy, then OK)", got)
	}
}

func TestRegenerateRetriesAnImageWhenGeminiIsBusy(t *testing.T) {
	for _, c := range []struct {
		part  string
		fail  func(*gemini.Fake)
		calls func(*gemini.Fake) int
	}{
		{"photo", func(f *gemini.Fake) { f.FailBandPhoto(gemini.ErrBusy, 1) }, (*gemini.Fake).BandPhotoCalls},
		{"cover", func(f *gemini.Fake) { f.FailAlbumCover(gemini.ErrBusy, 1) }, (*gemini.Fake).AlbumCoverCalls},
	} {
		t.Run(c.part, func(t *testing.T) {
			fake := gemini.NewFake()
			srv := newFastServer(t, fake)
			_, old := generate(t, srv, `{}`)
			c.fail(fake)

			resp, _ := regenerate(t, srv, old.ID, `{"part":"`+c.part+`"}`)

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
			if got := c.calls(fake); got != 3 {
				t.Errorf("Gemini got %d calls, want 3 (1 to generate, 1 busy, then OK)", got)
			}
		})
	}
}

func TestGenerateStopsAtOnceWhenAnImageFails(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailAlbumCover(gemini.ErrNotSignedIn, -1)
	srv := newFastServer(t, fake)

	status, msg := errorMessage(t, srv)

	if status == http.StatusOK {
		t.Fatal("status = 200, want an error")
	}
	if !strings.Contains(msg, "gcloud auth application-default login") {
		t.Errorf("error = %q, want it to tell how to sign in", msg)
	}
	if got := fake.AlbumCoverCalls(); got != 1 {
		t.Errorf("Gemini got %d Album Cover calls, want 1 (no retry)", got)
	}
}
