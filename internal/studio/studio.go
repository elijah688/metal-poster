// Package studio makes Posters from the parts that Gemini returns.
package studio

import (
	"context"
	"fmt"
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
	words, err := gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Words, error) {
		return s.gemini.Words(ctx, vibe)
	})
	if err != nil {
		return poster.Poster{}, fmt.Errorf("write the words: %w", err)
	}
	if err := words.Album.Check(); err != nil {
		return poster.Poster{}, fmt.Errorf("Gemini broke the rules: %w", err)
	}

	var (
		wg                 sync.WaitGroup
		photo, cover       poster.Image
		photoErr, coverErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		photo, photoErr = gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Image, error) {
			return s.gemini.BandPhoto(ctx, words)
		})
	}()
	go func() {
		defer wg.Done()
		cover, coverErr = gemini.Do(ctx, s.retry, func(ctx context.Context) (poster.Image, error) {
			return s.gemini.AlbumCover(ctx, words)
		})
	}()
	wg.Wait()
	if photoErr != nil {
		return poster.Poster{}, fmt.Errorf("make the Band Photo: %w", photoErr)
	}
	if coverErr != nil {
		return poster.Poster{}, fmt.Errorf("make the Album Cover: %w", coverErr)
	}

	return poster.Poster{Words: words, BandPhoto: photo, AlbumCover: cover}, nil
}
