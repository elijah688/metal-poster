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
}

// New returns a Studio that uses g.
func New(g gemini.Client) *Studio { return &Studio{gemini: g} }

// Generate makes a new Poster. It gets the words first, then the Band Photo
// and the Album Cover in parallel. The Vibe is optional.
func (s *Studio) Generate(ctx context.Context, vibe string) (poster.Poster, error) {
	words, err := s.gemini.Words(ctx, vibe)
	if err != nil {
		return poster.Poster{}, fmt.Errorf("write the words: %w", err)
	}

	var (
		wg                 sync.WaitGroup
		photo, cover       poster.Image
		photoErr, coverErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		photo, photoErr = s.gemini.BandPhoto(ctx, words)
	}()
	go func() {
		defer wg.Done()
		cover, coverErr = s.gemini.AlbumCover(ctx, words)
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
