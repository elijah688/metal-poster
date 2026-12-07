package web_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

func regenerate(t *testing.T, srv *httptest.Server, id, body string) (*http.Response, poster.Poster) {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/posters/"+id+"/regenerate", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST regenerate: %v", err)
	}
	defer resp.Body.Close()
	var p poster.Poster
	if resp.StatusCode == http.StatusOK {
		if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
			t.Fatalf("decode poster: %v", err)
		}
	}
	return resp, p
}

func load(t *testing.T, srv *httptest.Server, id string) poster.Poster {
	t.Helper()
	resp, err := http.Get(srv.URL + "/api/posters/" + id)
	if err != nil {
		t.Fatalf("GET poster: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET poster: status = %d, want 200", resp.StatusCode)
	}
	var p poster.Poster
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		t.Fatalf("decode poster: %v", err)
	}
	return p
}

func sameImage(a, b poster.Image) bool {
	return a.MIMEType == b.MIMEType && bytes.Equal(a.Data, b.Data)
}

// checkRegenerated checks that got kept the ID of old, that the server
// saved got in place of old, and that no other Poster folder appeared.
func checkRegenerated(t *testing.T, srv *httptest.Server, dir string, old, got poster.Poster) {
	t.Helper()
	if got.ID != old.ID {
		t.Errorf("ID = %q, want the same ID %q", got.ID, old.ID)
	}
	saved := load(t, srv, old.ID)
	if !reflect.DeepEqual(saved, got) {
		t.Error("the saved Poster differs from the regenerated Poster")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("posters dir has %d entries, want 1", len(entries))
	}
}

func TestRegenerateWordsKeepsTheImages(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())
	_, old := generate(t, srv, `{}`)

	resp, got := regenerate(t, srv, old.ID, `{"part":"words"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got.Band == old.Band {
		t.Errorf("Band = %q, want a new Band name", got.Band)
	}
	if got.Album.Title == old.Album.Title {
		t.Errorf("Album title = %q, want a new Album title", got.Album.Title)
	}
	// New words are only the Band name and the Album title (story 19).
	if !reflect.DeepEqual(got.Album.Tracklist, old.Album.Tracklist) {
		t.Error("Tracklist changed, want the same Tracklist")
	}
	if !sameImage(got.BandPhoto, old.BandPhoto) {
		t.Error("Band Photo changed, want the same Band Photo")
	}
	if !sameImage(got.AlbumCover, old.AlbumCover) {
		t.Error("Album Cover changed, want the same Album Cover")
	}
	checkRegenerated(t, srv, dir, old, got)
}

func TestRegenerateOneImageKeepsTheRest(t *testing.T) {
	cases := []struct {
		part        string
		name, other string
		pick        func(poster.Poster) (changed, kept poster.Image)
	}{
		{"cover", "Album Cover", "Band Photo", func(p poster.Poster) (poster.Image, poster.Image) { return p.AlbumCover, p.BandPhoto }},
		{"photo", "Band Photo", "Album Cover", func(p poster.Poster) (poster.Image, poster.Image) { return p.BandPhoto, p.AlbumCover }},
	}
	for _, c := range cases {
		t.Run(c.part, func(t *testing.T) {
			srv, dir := newServerIn(t, gemini.NewFake())
			_, old := generate(t, srv, `{}`)

			resp, got := regenerate(t, srv, old.ID, `{"part":"`+c.part+`"}`)

			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
			oldChanged, oldKept := c.pick(old)
			gotChanged, gotKept := c.pick(got)
			if len(gotChanged.Data) == 0 || sameImage(gotChanged, oldChanged) {
				t.Errorf("%s did not change, want a new %s", c.name, c.name)
			}
			if !sameImage(gotKept, oldKept) {
				t.Errorf("%s changed, want the same %s", c.other, c.other)
			}
			if !reflect.DeepEqual(got.Words, old.Words) {
				t.Errorf("words = %+v, want the same words %+v", got.Words, old.Words)
			}
			checkRegenerated(t, srv, dir, old, got)
		})
	}
}

func TestRegenerateWordsPassesTheVibeToGemini(t *testing.T) {
	fake := gemini.NewFake()
	srv := newServer(t, fake)
	_, old := generate(t, srv, `{}`)

	resp, _ := regenerate(t, srv, old.ID, `{"part":"words","vibe":"dial-up modem grief"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := fake.Vibes(); len(got) != 2 || got[1] != "dial-up modem grief" {
		t.Errorf("Gemini got Vibes %q, want the Vibe on the second call", got)
	}
}

func TestRegenerateRefusesBadInput(t *testing.T) {
	srv, _ := newServerIn(t, gemini.NewFake())
	_, p := generate(t, srv, `{}`)

	cases := []struct {
		name, id, body string
		want           int
	}{
		{"unknown part", p.ID, `{"part":"tracklist"}`, http.StatusBadRequest},
		{"no part", p.ID, `{}`, http.StatusBadRequest},
		{"not JSON", p.ID, `words`, http.StatusBadRequest},
		{"unknown Poster", "20260101-000000-deadbeef", `{"part":"words"}`, http.StatusNotFound},
		{"bad ID", "not-an-id", `{"part":"cover"}`, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if resp, _ := regenerate(t, srv, c.id, c.body); resp.StatusCode != c.want {
				t.Errorf("status = %d, want %d", resp.StatusCode, c.want)
			}
		})
	}
	if got := load(t, srv, p.ID); !reflect.DeepEqual(got, p) {
		t.Error("a refused request changed the saved Poster")
	}
}

func TestRegenerateWordsRetriesWhenGeminiIsBusy(t *testing.T) {
	fake := gemini.NewFake()
	srv := newFastServer(t, fake)
	_, old := generate(t, srv, `{}`)
	fake.FailWords(gemini.ErrBusy, 2)

	resp, got := regenerate(t, srv, old.ID, `{"part":"words"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 after retries", resp.StatusCode)
	}
	if got.Band == old.Band {
		t.Errorf("Band = %q, want a new Band name", got.Band)
	}
	if n := len(fake.Vibes()); n != 4 {
		t.Errorf("Gemini got %d Words calls, want 4 (1 to generate, 2 busy, then OK)", n)
	}
}

func TestRegenerateWordsRejectsATracklistOutsideTheRules(t *testing.T) {
	fake := gemini.NewFake()
	srv := newFastServer(t, fake)
	_, old := generate(t, srv, `{}`)
	fake.SetWords(wordsWith(tracklist(9, "3:00")))

	status, msg := refusal(t, srv, "/api/posters/"+old.ID+"/regenerate", `{"part":"words"}`)

	if status != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", status)
	}
	if !strings.Contains(msg, "Tracklist") {
		t.Errorf("error = %q, want it to name the Tracklist", msg)
	}
	if got := load(t, srv, old.ID); !reflect.DeepEqual(got, old) {
		t.Error("a rejected answer changed the saved Poster")
	}
}
