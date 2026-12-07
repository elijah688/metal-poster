package web_test

import (
	"bytes"
	"encoding/json"
	"net/http"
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
