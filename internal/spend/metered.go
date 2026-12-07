package spend

import (
	"context"
	"errors"
	"log"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

// Costs is the estimated price of one Gemini call of each kind.
type Costs struct {
	Words Cents // one words call to gemini-3.5-flash
	Image Cents // one 2K image from gemini-3-pro-image
}

// DefaultCosts are the Vertex AI list prices, rounded up: about $0.03 for
// the words and $0.134 for each image.
var DefaultCosts = Costs{Words: 3, Image: 14}

// Poster is the estimated cost of a whole Poster: the words and two images.
func (c Costs) Poster() Cents { return c.Words + 2*c.Image }

// Metered returns a Client that records the cost of each call to c in l.
// Wrap the raw client, so each retry is counted on its own.
//
// We assume that Vertex AI bills a call once it answers, also when the
// answer is bad (words that are not JSON, or no image). So every call is
// recorded, except the calls that Gemini did not answer: ErrBusy (429 or
// 5xx), ErrNotSignedIn and ErrNoProject. When in doubt, the ledger counts
// too much, not too little.
func Metered(c gemini.Client, l *Ledger, costs Costs) gemini.Client {
	return metered{c: c, l: l, costs: costs}
}

type metered struct {
	c     gemini.Client
	l     *Ledger
	costs Costs
}

func (m metered) Words(ctx context.Context, vibe string) (poster.Words, error) {
	w, err := m.c.Words(ctx, vibe)
	m.record(err, m.costs.Words)
	return w, err
}

func (m metered) BandPhoto(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := m.c.BandPhoto(ctx, w)
	m.record(err, m.costs.Image)
	return img, err
}

func (m metered) AlbumCover(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := m.c.AlbumCover(ctx, w)
	m.record(err, m.costs.Image)
	return img, err
}

func (m metered) record(callErr error, c Cents) {
	for _, unbilled := range []error{gemini.ErrBusy, gemini.ErrNotSignedIn, gemini.ErrNoProject} {
		if errors.Is(callErr, unbilled) {
			return
		}
	}
	if err := m.l.Add(c); err != nil {
		// The call is done and paid for; failing it now would waste it.
		log.Printf("spend: %v", err)
	}
}
