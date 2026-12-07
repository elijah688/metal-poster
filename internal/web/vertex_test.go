package web_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
)

// fakeVertex stands in for Vertex AI behind the real gemini.Vertex client.
// It answers in-process, so there is no network call and no cost. It keeps
// the body of each image request.
type fakeVertex struct {
	words  string // the text of the words answer
	status int    // if set, every call fails with this HTTP status
	image  []byte // the PNG in each image answer

	mu     sync.Mutex
	images []string // the bodies of the image requests
}

// newFakeVertex returns a fakeVertex that writes good words and answers
// with a 300×200 PNG.
func newFakeVertex(t *testing.T) *fakeVertex {
	t.Helper()
	return &fakeVertex{
		words: `{"band":"Rust Hymnal","album":"Static Communion","tracks":[` +
			strings.Repeat(`{"title":"Wire Mother","seconds":190},`, 9) +
			`{"title":"Last Dial Tone","seconds":228}]}`,
		image: picture(t, 300, 200, "image/png").Data,
	}
}

// client returns the real Vertex client, wired to f.
func (f *fakeVertex) client(t *testing.T) gemini.Client {
	t.Helper()
	t.Setenv("GOOGLE_CLOUD_PROJECT", "test-project")
	return gemini.NewVertex(gemini.WithHTTPClient(&http.Client{Transport: f}))
}

func (f *fakeVertex) RoundTrip(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", "application/json")
	switch {
	case f.status != 0:
		rec.WriteHeader(f.status)
		json.NewEncoder(rec).Encode(map[string]any{"error": map[string]any{
			"code": f.status, "message": "fake Vertex AI says no", "status": http.StatusText(f.status),
		}})
	case strings.Contains(r.URL.Path, "image"):
		f.mu.Lock()
		f.images = append(f.images, string(body))
		f.mu.Unlock()
		json.NewEncoder(rec).Encode(map[string]any{"candidates": []any{map[string]any{
			"content": map[string]any{"role": "model", "parts": []any{map[string]any{
				"inlineData": map[string]any{"mimeType": "image/png", "data": f.image},
			}}},
		}}})
	default:
		json.NewEncoder(rec).Encode(map[string]any{"candidates": []any{map[string]any{
			"content": map[string]any{"role": "model", "parts": []any{map[string]any{"text": f.words}}},
		}}})
	}
	return rec.Result(), nil
}

func (f *fakeVertex) imageRequests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.images...)
}

func TestVertexMakesAPosterWithCroppedImages(t *testing.T) {
	f := newFakeVertex(t)
	srv := newServer(t, f.client(t))

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if p.Band != "Rust Hymnal" || len(p.Album.Tracklist) != 10 {
		t.Errorf("words = %+v, want Rust Hymnal with 10 songs", p.Words)
	}
	if got := p.Album.Tracklist[0].Length; got != "3:10" {
		t.Errorf("first song length = %q, want 3:10", got)
	}
	if got := pngSize(t, "Band Photo", p.BandPhoto); got.X != 132 || got.Y != 198 {
		t.Errorf("Band Photo size = %v, want (132,198) (2:3)", got)
	}
	if got := pngSize(t, "Album Cover", p.AlbumCover); got.X != 200 || got.Y != 200 {
		t.Errorf("Album Cover size = %v, want (200,200) (1:1)", got)
	}
}

// ADR-0001: the page sets all text, so Gemini must paint none.
func TestImagePromptsAskForNoTextLettersOrLogos(t *testing.T) {
	f := newFakeVertex(t)
	srv := newServer(t, f.client(t))

	if resp, _ := generate(t, srv, `{}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	reqs := f.imageRequests()
	if len(reqs) != 2 {
		t.Fatalf("Vertex AI got %d image requests, want 2", len(reqs))
	}
	for i, body := range reqs {
		b := strings.ToLower(body)
		for _, want := range []string{"no text", "no letters", "no logos"} {
			if !strings.Contains(b, want) {
				t.Errorf("image request %d does not say %q:\n%s", i+1, want, body)
			}
		}
	}
}

func TestVertexErrorsAreClear(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*fakeVertex)
		status int
		want   string
	}{
		{"words not JSON", func(f *fakeVertex) { f.words = "Sorry, here is a band: Rust Hymnal!" }, http.StatusBadGateway, "not return the words as JSON"},
		{"garbled JSON", func(f *fakeVertex) { f.words = `{"band":"Rust Hymnal","album":` }, http.StatusBadGateway, "not return the words as JSON"},
		{"403", func(f *fakeVertex) { f.status = http.StatusForbidden }, http.StatusBadGateway, "gcloud services enable aiplatform.googleapis.com"},
		{"401", func(f *fakeVertex) { f.status = http.StatusUnauthorized }, http.StatusUnauthorized, "gcloud auth application-default login"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFakeVertex(t)
			c.change(f)
			srv := newFastServer(t, f.client(t))

			status, msg := errorMessage(t, srv)

			if status != c.status {
				t.Errorf("status = %d, want %d", status, c.status)
			}
			if !strings.Contains(msg, c.want) {
				t.Errorf("error = %q, want it to say %q", msg, c.want)
			}
		})
	}
}

func TestVertexWithNoProjectSaysHowToSetOne(t *testing.T) {
	// No project in the environment and no gcloud on the PATH.
	t.Setenv("GOOGLE_CLOUD_PROJECT", "")
	t.Setenv("PATH", t.TempDir())
	srv := newServer(t, gemini.NewVertex())

	status, msg := errorMessage(t, srv)

	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
	if !strings.Contains(msg, "gcloud config set project") {
		t.Errorf("error = %q, want it to name gcloud config set project", msg)
	}
}
