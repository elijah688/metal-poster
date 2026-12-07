package gemini

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"
	"time"

	"github.com/elijah688/metal-poster/internal/poster"
)

// Fake is a Client that returns canned words and placeholder images. It
// makes no network calls. `make run-fake` and the tests both use it.
//
// Each call returns other words or another image than the call before, so a
// regenerated part looks different. The first call of each method always
// returns the same thing.
type Fake struct {
	mu        sync.Mutex
	vibes     []string
	words     *poster.Words
	wordsFail failure

	photo, cover fakeImage
	meet         time.Duration // from WaitForBothImages
}

// fakeImage is the state of one image method of a Fake.
type fakeImage struct {
	img     *poster.Image // from SetBandPhoto or SetAlbumCover
	fail    failure
	calls   int
	started chan struct{} // closed on the first call, after WaitForBothImages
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

// Words returns the words from SetWords, or else a canned Band and Album, in
// turn from a short list.
func (f *Fake) Words(_ context.Context, vibe string) (poster.Words, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := len(f.vibes)
	f.vibes = append(f.vibes, vibe)
	if err := f.wordsFail.next(); err != nil {
		return poster.Words{}, err
	}
	if f.words != nil {
		return *f.words, nil
	}
	return cannedWords[n%len(cannedWords)], nil
}

var cannedWords = []poster.Words{
	{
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
	},
	{
		Band: "Velvet Shrapnel",
		Album: poster.Album{
			Title: "Northbound Exit Wounds",
			Tracklist: []poster.Track{
				{Title: "Paper Lungs", Length: "3:05"},
				{Title: "Halogen", Length: "3:33"},
				{Title: "Spit the Hook", Length: "2:49"},
				{Title: "Mother Static", Length: "3:51"},
				{Title: "Glass Jaw Choir", Length: "3:14"},
				{Title: "Low Tide Riot", Length: "2:37"},
				{Title: "Sermon for a Pager", Length: "3:58"},
				{Title: "Copper Taste", Length: "3:22"},
				{Title: "Ninth Floor Fever", Length: "3:09"},
				{Title: "Smother the Radio", Length: "3:44"},
				{Title: "Ashtray Heaven", Length: "3:30"},
			},
		},
	},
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

// WaitForBothImages makes the first BandPhoto call and the first
// AlbumCover call each wait until the other has started. If the other does
// not start within d, the call fails. A test uses it to check that the two
// images are made in parallel.
func (f *Fake) WaitForBothImages(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.meet = d
	f.photo.started = make(chan struct{})
	f.cover.started = make(chan struct{})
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
// SetBandPhoto. Each call makes the placeholder a little lighter.
func (f *Fake) BandPhoto(context.Context, poster.Words) (poster.Image, error) {
	return f.image(&f.photo, &f.cover, 64, 96, color.RGBA{0x2a, 0x2a, 0x2e, 0xff})
}

// AlbumCover returns a dark red 1:1 placeholder PNG, or the picture from
// SetAlbumCover. Each call makes the placeholder a little lighter.
func (f *Fake) AlbumCover(context.Context, poster.Words) (poster.Image, error) {
	return f.image(&f.cover, &f.photo, 64, 64, color.RGBA{0x5a, 0x10, 0x14, 0xff})
}

// image is the body of BandPhoto and AlbumCover. fi is the state of the
// called method, and other is the state of the other image method.
func (f *Fake) image(fi, other *fakeImage, w, h int, c color.RGBA) (poster.Image, error) {
	f.mu.Lock()
	fi.calls++
	meet, otherStarted := f.meet, other.started
	if meet > 0 && fi.calls == 1 {
		close(fi.started)
	}
	f.mu.Unlock()

	if meet > 0 {
		select {
		case <-otherStarted:
		case <-time.After(meet):
			return poster.Image{}, errors.New("fake: the other image did not start: the images are not made in parallel")
		}
	}

	f.mu.Lock()
	defer f.mu.Unlock()
	if err := fi.fail.next(); err != nil {
		return poster.Image{}, err
	}
	if fi.img != nil {
		return *fi.img, nil
	}
	// A shade step: 0 for the first call, then 8, 16 and so on, back to 0
	// after 8 calls.
	step := uint8((fi.calls-1)%8) * 8
	return placeholder(w, h, color.RGBA{c.R + step, c.G + step, c.B + step, 0xff})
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
