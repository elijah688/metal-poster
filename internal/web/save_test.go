package web_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

func TestGenerateSavesThePosterInItsOwnFolder(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if p.ID == "" {
		t.Fatal("Poster has no ID")
	}
	folder := filepath.Join(dir, p.ID)

	raw, err := os.ReadFile(filepath.Join(folder, "words.json"))
	if err != nil {
		t.Fatalf("read the saved words: %v", err)
	}
	var w poster.Words
	if err := json.Unmarshal(raw, &w); err != nil {
		t.Fatalf("decode the saved words: %v", err)
	}
	if w.Band != "Rust Hymnal" || w.Album.Title != "Static Communion" || len(w.Album.Tracklist) != 10 {
		t.Errorf("saved words = %+v, want the Fake's Band, Album and 10 tracks", w)
	}

	for file, img := range map[string]poster.Image{"band-photo.png": p.BandPhoto, "album-cover.png": p.AlbumCover} {
		got, err := os.ReadFile(filepath.Join(folder, file))
		if err != nil {
			t.Errorf("read %s: %v", file, err)
			continue
		}
		if !bytes.Equal(got, img.Data) {
			t.Errorf("%s differs from the image the API returned", file)
		}
	}
}

func TestEachPosterGetsItsOwnFolder(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())

	_, first := generate(t, srv, `{}`)
	_, second := generate(t, srv, `{}`)

	if first.ID == "" || first.ID == second.ID {
		t.Fatalf("IDs = %q and %q, want two different IDs", first.ID, second.ID)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("posters dir has %d entries, want 2", len(entries))
	}
}

func TestASavedPosterLoadsByID(t *testing.T) {
	srv, _ := newServerIn(t, gemini.NewFake())
	_, want := generate(t, srv, `{}`)

	resp, err := http.Get(srv.URL + "/api/posters/" + want.ID)
	if err != nil {
		t.Fatalf("GET poster: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var got poster.Poster
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode poster: %v", err)
	}
	if got.ID != want.ID || got.Band != want.Band || got.Album.Title != want.Album.Title ||
		len(got.Album.Tracklist) != len(want.Album.Tracklist) {
		t.Errorf("loaded %+v, want the words of the generated Poster", got.Words)
	}
	for name, pair := range map[string][2]poster.Image{
		"Band Photo":  {got.BandPhoto, want.BandPhoto},
		"Album Cover": {got.AlbumCover, want.AlbumCover},
	} {
		if pair[0].MIMEType != pair[1].MIMEType || !bytes.Equal(pair[0].Data, pair[1].Data) {
			t.Errorf("loaded %s differs from the generated one", name)
		}
	}
}

func TestLoadingAnUnknownPosterIsNotFound(t *testing.T) {
	srv, _ := newServerIn(t, gemini.NewFake())

	for _, id := range []string{"20260101-000000-deadbeef", "not-an-id"} {
		resp, err := http.Get(srv.URL + "/api/posters/" + id)
		if err != nil {
			t.Fatalf("GET poster: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", id, resp.StatusCode)
		}
	}
}

// rendered returns a PNG of the given size, like the one the page renders.
func rendered(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sendPNG(t *testing.T, srv *httptest.Server, id string, body []byte) *http.Response {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/posters/"+id+"/png", "image/png", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST png: %v", err)
	}
	resp.Body.Close()
	return resp
}

func TestDownloadedPNGIsSavedInThePostersFolder(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())
	_, p := generate(t, srv, `{}`)
	want := rendered(t, 2400, 3600)

	resp := sendPNG(t, srv, p.ID, want)

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
	got, err := os.ReadFile(filepath.Join(dir, p.ID, "poster.png"))
	if err != nil {
		t.Fatalf("read the saved PNG: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Error("the saved PNG differs from the PNG the page sent")
	}
}

func TestPNGUploadRefusesBadInput(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())
	_, p := generate(t, srv, `{}`)

	cases := []struct {
		name string
		id   string
		body []byte
		want int
	}{
		{"not a PNG", p.ID, []byte("hello"), http.StatusBadRequest},
		{"wrong size", p.ID, rendered(t, 240, 360), http.StatusBadRequest},
		{"unknown Poster", "20260101-000000-deadbeef", rendered(t, 2400, 3600), http.StatusNotFound},
		{"bad ID", "not-an-id", rendered(t, 2400, 3600), http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sendPNG(t, srv, c.id, c.body).StatusCode; got != c.want {
				t.Errorf("status = %d, want %d", got, c.want)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(dir, p.ID, "poster.png")); err == nil {
		t.Error("a refused PNG was saved")
	}
}
