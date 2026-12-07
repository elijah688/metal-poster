// Package poster holds the Poster types that the app generates and shows.
// The terms follow GLOSSARY.md.
package poster

// Poster is the finished artwork for one invented Album.
type Poster struct {
	// ID names the Poster's folder under posters/. It is stable: regenerating
	// a part keeps the ID.
	ID string `json:"id"`
	Words
	BandPhoto  Image `json:"bandPhoto"`
	AlbumCover Image `json:"albumCover"`
}

// Words are all the text on a Poster. Gemini writes them, and the page
// sets them as real type over the images (ADR-0001).
type Words struct {
	Band  string `json:"band"`
	Album Album  `json:"album"`
}

// Album is the invented record that a Poster celebrates.
type Album struct {
	Title     string  `json:"title"`
	Tracklist []Track `json:"tracklist"`
}

// Track is one song on the Tracklist.
type Track struct {
	Title  string `json:"title"`
	Length string `json:"length"` // m:ss, for example "3:12"
}

// Image is a generated picture: the Band Photo or the Album Cover.
// Data is encoded as base64 in JSON.
type Image struct {
	MIMEType string `json:"mimeType"`
	Data     []byte `json:"data"`
}
