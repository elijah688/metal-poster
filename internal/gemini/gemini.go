// Package gemini is the app's boundary to Gemini. The real Vertex AI client
// and the fake both satisfy Client.
package gemini

import (
	"context"

	"github.com/elijah688/metal-poster/internal/poster"
)

// Client makes each part of a Poster. Each part has its own method, so the
// app can regenerate one part and keep the others.
type Client interface {
	// Words invents the Band, the Album title and the Tracklist.
	// The Vibe is optional; when it is blank, Gemini picks.
	Words(ctx context.Context, vibe string) (poster.Words, error)
	// BandPhoto generates the picture of the Band, with no text in it.
	BandPhoto(ctx context.Context, w poster.Words) (poster.Image, error)
	// AlbumCover generates the Album artwork, with no text in it.
	AlbumCover(ctx context.Context, w poster.Words) (poster.Image, error)
}
