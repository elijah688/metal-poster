package web_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

// tracklist returns n songs with the given lengths, in turn.
func tracklist(n int, lengths ...string) []poster.Track {
	tracks := make([]poster.Track, n)
	for i := range tracks {
		tracks[i] = poster.Track{Title: "Song", Length: lengths[i%len(lengths)]}
	}
	return tracks
}

func wordsWith(tracks []poster.Track) poster.Words {
	return poster.Words{Band: "Rust Hymnal", Album: poster.Album{Title: "Static Communion", Tracklist: tracks}}
}

func TestGenerateAcceptsTracklistsInsideTheRules(t *testing.T) {
	for name, tracks := range map[string][]poster.Track{
		"10 songs":             tracklist(10, "3:00"),
		"12 songs":             tracklist(12, "3:00"),
		"shortest and longest": tracklist(10, "2:30", "4:00"),
	} {
		t.Run(name, func(t *testing.T) {
			fake := gemini.NewFake()
			fake.SetWords(wordsWith(tracks))
			srv := newFastServer(t, fake)

			resp, p := generate(t, srv, `{}`)

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
			if len(p.Album.Tracklist) != len(tracks) {
				t.Errorf("Tracklist has %d songs, want %d", len(p.Album.Tracklist), len(tracks))
			}
		})
	}
}

func TestGenerateRejectsTracklistsOutsideTheRules(t *testing.T) {
	for name, tracks := range map[string][]poster.Track{
		"9 songs":       tracklist(9, "3:00"),
		"13 songs":      tracklist(13, "3:00"),
		"too short":     tracklist(10, "3:00", "2:29"),
		"too long":      tracklist(10, "3:00", "4:01"),
		"not a length":  tracklist(10, "3:00", "three minutes"),
		"bad seconds":   tracklist(10, "3:00", "3:75"),
		"no song title": append(tracklist(9, "3:00"), poster.Track{Length: "3:00"}),
	} {
		t.Run(name, func(t *testing.T) {
			fake := gemini.NewFake()
			fake.SetWords(wordsWith(tracks))
			srv := newFastServer(t, fake)

			status, msg := errorMessage(t, srv)

			if status != http.StatusBadGateway {
				t.Errorf("status = %d, want 502", status)
			}
			if !strings.Contains(msg, "Tracklist") {
				t.Errorf("error = %q, want it to name the Tracklist", msg)
			}
		})
	}
}
