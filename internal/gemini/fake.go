package gemini

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

	"github.com/elijah688/metal-poster/internal/poster"
)

// Fake is a Client that returns canned words and placeholder images. It
// makes no network calls. `make run-fake` and the tests both use it.
type Fake struct {
	mu        sync.Mutex
	vibes     []string
	words     *poster.Words
	wordsFail failure
}

// failure is an error that a Fake method returns for its next n calls.
type failure struct {
	err error
	n   int
}

// next returns the error for this call, if one is left.
func (f *failure) next() error {
	if f.n == 0 {
		return nil
	}
	f.n--
	return f.err
}

// NewFake returns a Fake.
func NewFake() *Fake { return &Fake{} }

// FailWords makes the next n calls to Words return err, for example
// ErrBusy or ErrNotSignedIn. Use n < 0 to fail every call.
func (f *Fake) FailWords(err error, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.wordsFail = failure{err: err, n: n}
}

// SetWords makes Words return w in place of the canned words.
func (f *Fake) SetWords(w poster.Words) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.words = &w
}

// Vibes returns each Vibe that Words received, in order.
func (f *Fake) Vibes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.vibes...)
}

// Words returns a canned Band and Album, or the words from SetWords.
func (f *Fake) Words(_ context.Context, vibe string) (poster.Words, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.vibes = append(f.vibes, vibe)
	if err := f.wordsFail.next(); err != nil {
		return poster.Words{}, err
	}
	if f.words != nil {
		return *f.words, nil
	}
	return poster.Words{
		Band: "Rust Hymnal",
		Album: poster.Album{
			Title: "Static Communion",
			Tracklist: []poster.Track{
				{Title: "Wire Mother", Length: "3:12"},
				{Title: "Drown the Signal", Length: "3:41"},
				{Title: "Hollow Chorus", Length: "2:58"},
				{Title: "Bleach Halo", Length: "3:27"},
				{Title: "Pressure Point Prayer", Length: "3:55"},
				{Title: "Cold Feedback", Length: "2:44"},
				{Title: "Teeth of the Week", Length: "3:19"},
				{Title: "Basement Sun", Length: "3:36"},
				{Title: "Unplug the Saint", Length: "3:03"},
				{Title: "Last Dial Tone", Length: "3:48"},
			},
		},
	}, nil
}

// BandPhoto returns a dark grey placeholder PNG.
func (f *Fake) BandPhoto(context.Context, poster.Words) (poster.Image, error) {
	return placeholder(color.RGBA{0x2a, 0x2a, 0x2e, 0xff})
}

// AlbumCover returns a dark red placeholder PNG.
func (f *Fake) AlbumCover(context.Context, poster.Words) (poster.Image, error) {
	return placeholder(color.RGBA{0x5a, 0x10, 0x14, 0xff})
}

func placeholder(c color.Color) (poster.Image, error) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return poster.Image{}, err
	}
	return poster.Image{MIMEType: "image/png", Data: buf.Bytes()}, nil
}
