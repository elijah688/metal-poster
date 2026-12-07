package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
	"github.com/elijah688/metal-poster/internal/web"
)

func newServer(t *testing.T, g gemini.Client) *httptest.Server {
	t.Helper()
	srv, _ := newServerIn(t, g)
	return srv
}

// newServerIn starts a server that saves Posters in a temp dir, and returns
// that dir too. The spend ledger goes in another temp dir.
func newServerIn(t *testing.T, g gemini.Client, opts ...web.Option) (*httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	opts = append([]web.Option{web.WithLedger(filepath.Join(t.TempDir(), "spend.json"))}, opts...)
	srv := httptest.NewServer(web.NewServer(g, dir, opts...))
	t.Cleanup(srv.Close)
	return srv, dir
}

func generate(t *testing.T, srv *httptest.Server, body string) (*http.Response, poster.Poster) {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/posters", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /api/posters: %v", err)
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

func TestGenerateReturnsAFullPoster(t *testing.T) {
	srv := newServer(t, gemini.NewFake())

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if p.Band == "" {
		t.Error("Poster has no Band name")
	}
	if p.Album.Title == "" {
		t.Error("Poster has no Album title")
	}
	if len(p.Album.Tracklist) == 0 {
		t.Error("Poster has no Tracklist")
	}
	for i, tr := range p.Album.Tracklist {
		if tr.Title == "" || tr.Length == "" {
			t.Errorf("track %d = %+v, want a title and a length", i+1, tr)
		}
	}
	for name, img := range map[string]poster.Image{"Band Photo": p.BandPhoto, "Album Cover": p.AlbumCover} {
		if img.MIMEType != "image/png" || len(img.Data) == 0 {
			t.Errorf("%s = %q with %d bytes, want a PNG", name, img.MIMEType, len(img.Data))
		}
	}
}

func TestPageHasAVibeBoxAndAGenerateButton(t *testing.T) {
	srv := newServer(t, gemini.NewFake())

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	for _, want := range []string{`id="vibe"`, `id="generate"`, "app.js", `id="download"`, "download.js",
		`id="regenerate-words"`, `id="regenerate-cover"`, `id="regenerate-photo"`, "regenerate.js",
		`id="spend"`, "spend.js"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("page has no %s", want)
		}
	}
}

func TestGeneratePassesTheVibeToGemini(t *testing.T) {
	fake := gemini.NewFake()
	srv := newServer(t, fake)

	resp, _ := generate(t, srv, `{"vibe":"swamp gospel with turntables"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := fake.Vibes(); len(got) != 1 || got[0] != "swamp gospel with turntables" {
		t.Errorf("Gemini got Vibes %q, want [\"swamp gospel with turntables\"]", got)
	}
}

func TestGenerateWithoutAVibeLetsGeminiPick(t *testing.T) {
	fake := gemini.NewFake()
	srv := newServer(t, fake)

	resp, _ := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := fake.Vibes(); len(got) != 1 || got[0] != "" {
		t.Errorf("Gemini got Vibes %q, want one blank Vibe", got)
	}
}
