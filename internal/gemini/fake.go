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

	photo, cover fakeImage
}

// fakeImage is the state of one image method of a Fake.
type fakeImage struct {
	img   *poster.Image // from SetBandPhoto or SetAlbumCover
	fail  failure
	calls int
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

// SetBandPhoto makes BandPhoto return img in place of the placeholder,
// for example a JPEG of an odd size.
func (f *Fake) SetBandPhoto(img poster.Image) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.photo.img = &img
}

// SetAlbumCover makes AlbumCover return img in place of the placeholder.
func (f *Fake) SetAlbumCover(img poster.Image) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cover.img = &img
}

// FailBandPhoto makes the next n calls to BandPhoto return err. Use n < 0
// to fail every call.
func (f *Fake) FailBandPhoto(err error, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.photo.fail = failure{err: err, n: n}
}

// FailAlbumCover makes the next n calls to AlbumCover return err. Use
// n < 0 to fail every call.
func (f *Fake) FailAlbumCover(err error, n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cover.fail = failure{err: err, n: n}
}

// BandPhotoCalls returns how many times BandPhoto was called.
func (f *Fake) BandPhotoCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.photo.calls
}

// AlbumCoverCalls returns how many times AlbumCover was called.
func (f *Fake) AlbumCoverCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cover.calls
}

// BandPhoto returns a dark grey 2:3 placeholder PNG, or the picture from
// SetBandPhoto.
func (f *Fake) BandPhoto(context.Context, poster.Words) (poster.Image, error) {
	return f.image(&f.photo, 64, 96, color.RGBA{0x2a, 0x2a, 0x2e, 0xff})
}

// AlbumCover returns a dark red 1:1 placeholder PNG, or the picture from
// SetAlbumCover.
func (f *Fake) AlbumCover(context.Context, poster.Words) (poster.Image, error) {
	return f.image(&f.cover, 64, 64, color.RGBA{0x5a, 0x10, 0x14, 0xff})
}

func (f *Fake) image(fi *fakeImage, w, h int, c color.Color) (poster.Image, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fi.calls++
	if err := fi.fail.next(); err != nil {
		return poster.Image{}, err
	}
	if fi.img != nil {
		return *fi.img, nil
	}
	return placeholder(w, h, c)
}

func placeholder(w, h int, c color.Color) (poster.Image, error) {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return poster.Image{}, err
	}
	return poster.Image{MIMEType: "image/png", Data: buf.Bytes()}, nil
}
