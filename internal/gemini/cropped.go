package gemini

import (
	"context"
	"fmt"

	"github.com/elijah688/metal-poster/internal/crop"
	"github.com/elijah688/metal-poster/internal/poster"
)

// Ratio is the width:height shape of a picture in the layout.
type Ratio struct{ W, H int }

// String gives the ratio as Gemini takes it, for example "2:3".
func (r Ratio) String() string { return fmt.Sprintf("%d:%d", r.W, r.H) }

// The shapes in the layout. The Band Photo fills the 2:3 Poster; the Album
// Cover is the round label of the Platinum Disc.
var (
	BandPhotoRatio  = Ratio{2, 3}
	AlbumCoverRatio = Ratio{1, 1}
)

// Cropped returns a Client that centre-crops each image from c to its
// Ratio and returns it as a PNG. Gemini can ignore the size it gets, so
// the page always gets the right shape.
func Cropped(c Client) Client { return cropped{c} }

type cropped struct{ Client }

func (c cropped) BandPhoto(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := c.Client.BandPhoto(ctx, w)
	if err != nil {
		return img, err
	}
	return crop.Fit(img, BandPhotoRatio.W, BandPhotoRatio.H)
}

func (c cropped) AlbumCover(ctx context.Context, w poster.Words) (poster.Image, error) {
	img, err := c.Client.AlbumCover(ctx, w)
	if err != nil {
		return img, err
	}
	return crop.Fit(img, AlbumCoverRatio.W, AlbumCoverRatio.H)
}
