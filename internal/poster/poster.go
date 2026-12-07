// Package poster holds the Poster types that the app generates and shows.
// The terms follow GLOSSARY.md.
package poster

import (
	"fmt"
	"strconv"
	"strings"
)

// Poster is the finished artwork for one invented Album.
type Poster struct {
	// ID names the Poster's folder under posters/. It is stable: regenerating
	// a part keeps the ID.
	ID string `json:"id"`
	// Vibe is the Vibe the Poster was made from, or "" if Gemini picked.
	// Regenerating a part uses it again unless the request gives another.
	Vibe string `json:"vibe"`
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

// The Tracklist rules from the spec.
const (
	MinTracks = 10
	MaxTracks = 12
	MinLength = 150 // seconds, 2:30
	MaxLength = 240 // seconds, 4:00
)

// Check returns an error if the Tracklist breaks the rules: 10–12 songs,
// each with a title and a length of 2:30–4:00.
func (a Album) Check() error {
	if n := len(a.Tracklist); n < MinTracks || n > MaxTracks {
		return fmt.Errorf("the Tracklist has %d songs, want %d–%d", n, MinTracks, MaxTracks)
	}
	for i, t := range a.Tracklist {
		if strings.TrimSpace(t.Title) == "" {
			return fmt.Errorf("Tracklist song %d has no title", i+1)
		}
		secs, err := ParseLength(t.Length)
		if err != nil {
			return fmt.Errorf("Tracklist song %d: %w", i+1, err)
		}
		if secs < MinLength || secs > MaxLength {
			return fmt.Errorf("Tracklist song %d is %s long, want %s–%s",
				i+1, t.Length, FormatLength(MinLength), FormatLength(MaxLength))
		}
	}
	return nil
}

// ParseLength turns an m:ss length into seconds.
func ParseLength(s string) (int, error) {
	m, ss, ok := strings.Cut(s, ":")
	mins, err1 := strconv.Atoi(m)
	secs, err2 := strconv.Atoi(ss)
	if !ok || len(ss) != 2 || err1 != nil || err2 != nil || mins < 0 || secs < 0 || secs > 59 {
		return 0, fmt.Errorf("length %q is not m:ss", s)
	}
	return mins*60 + secs, nil
}

// FormatLength turns seconds into an m:ss length, for example 192 into "3:12".
func FormatLength(secs int) string {
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// Image is a generated picture: the Band Photo or the Album Cover.
// Data is encoded as base64 in JSON.
type Image struct {
	MIMEType string `json:"mimeType"`
	Data     []byte `json:"data"`
}
