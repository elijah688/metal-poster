// Package studio makes Posters from the parts that Gemini returns.
package studio

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

// Studio makes Posters with a Gemini client.
type Studio struct {
	gemini gemini.Client
	retry  gemini.Retry
}

// Option changes how a Studio works.
type Option func(*Studio)

// WithRetry sets how a Studio retries when Gemini is busy. The default is
// gemini.DefaultRetry.
func WithRetry(r gemini.Retry) Option { return func(s *Studio) { s.retry = r } }

// New returns a Studio that uses g. It crops every image from g to the
// layout's shape.
func New(g gemini.Client, opts ...Option) *Studio {
	s := &Studio{gemini: gemini.Cropped(g), retry: gemini.DefaultRetry}
	for _, o := range opts {
		o(s)
	}
	return s
}

// Generate makes a new Poster. It gets the words first, then the Band Photo
// and the Album Cover in parallel. The Vibe is optional.
func (s *Studio) Generate(ctx context.Context, vibe string) (poster.Poster, error) {
	words, err := s.words(ctx, vibe)
	if err != nil {
		return poster.Poster{}, err
	}

	var (
		wg                 sync.WaitGroup
		photo, cover       poster.Image
		photoErr, coverErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		photo, photoErr = s.bandPhoto(ctx, words)
	}()
	go func() {
		defer wg.Done()
		cover, coverErr = s.albumCover(ctx, words)
	}()
	wg.Wait()
	if photoErr != nil {
		return poster.Poster{}, photoErr
	}
	if coverErr != nil {
		return poster.Poster{}, coverErr
	}

	return poster.Poster{Words: words, BandPhoto: photo, AlbumCover: cover}, nil
}

// words asks Gemini for the words, retries while Gemini is busy, and checks
// the Tracklist rules.
func (s *Studio) words(ctx context.Context, vibe string) (poster.Words, error) {
	w, err := gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Words, error) {
		return s.gemini.Words(ctx, vibe)
	})
	if err != nil {
		return poster.Words{}, fmt.Errorf("write the words: %w", err)
	}
	if err := w.Album.Check(); err != nil {
		return poster.Words{}, fmt.Errorf("Gemini broke the rules: %w", err)
	}
	return w, nil
}

// bandPhoto asks Gemini for the Band Photo and retries while Gemini is busy.
func (s *Studio) bandPhoto(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Image, error) {
		return s.gemini.BandPhoto(ctx, w)
	})
	if err != nil {
		return poster.Image{}, fmt.Errorf("make the Band Photo: %w", err)
	}
	return img, nil
}

// albumCover asks Gemini for the Album Cover and retries while Gemini is
// busy.
func (s *Studio) albumCover(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Image, error) {
		return s.gemini.AlbumCover(ctx, w)
	})
	if err != nil {
		return poster.Image{}, fmt.Errorf("make the Album Cover: %w", err)
	}
	return img, nil
}

// Part is one part of a Poster that can be regenerated on its own.
type Part string

const (
	// PartWords is the Band name and the Album title. The Tracklist stays.
	PartWords Part = "words"
	// PartAlbumCover is the Album Cover.
	PartAlbumCover Part = "cover"
	// PartBandPhoto is the Band Photo.
	PartBandPhoto Part = "photo"
)

// parts are all the Parts, in the order that the page shows them.
var parts = []Part{PartWords, PartAlbumCover, PartBandPhoto}

// Valid tells if p is one of the known parts.
func (p Part) Valid() bool { return slices.Contains(parts, p) }

// PartNames lists the known parts for a message, for example
// `"words", "cover" or "photo"`.
func PartNames() string {
	q := make([]string, len(parts))
	for i, p := range parts {
		q[i] = fmt.Sprintf("%q", p)
	}
	return strings.Join(q[:len(q)-1], ", ") + " or " + q[len(q)-1]
}

// Regenerate makes part of p again and keeps the other parts. The images use
// the current words. The Vibe is optional and only steers new words.
func (s *Studio) Regenerate(ctx context.Context, p poster.Poster, part Part, vibe string) (poster.Poster, error) {
	var err error
	switch part {
	case PartWords:
		var w poster.Words
		if w, err = s.words(ctx, vibe); err == nil {
			p.Band, p.Album.Title = w.Band, w.Album.Title
		}
	case PartAlbumCover:
		p.AlbumCover, err = s.albumCover(ctx, p.Words)
	case PartBandPhoto:
		p.BandPhoto, err = s.bandPhoto(ctx, p.Words)
	default:
		err = fmt.Errorf("unknown part %q", part)
	}
	if err != nil {
		return poster.Poster{}, err
	}
	return p, nil
}
