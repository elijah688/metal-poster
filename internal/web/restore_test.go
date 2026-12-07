package web_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
)

// restore sends p to PUT /api/posters/{id}, as the page's Undo does.
func restore(t *testing.T, srv *httptest.Server, id string, body []byte) (*http.Response, poster.Poster) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/api/posters/"+id, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT poster: %v", err)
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

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRestorePutsBackThePosterBeforeARegenerate(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())
	_, old := generate(t, srv, `{}`)
	_, changed := regenerate(t, srv, old.ID, `{"part":"cover"}`)

	resp, got := restore(t, srv, old.ID, mustJSON(t, old))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if !reflect.DeepEqual(got, old) {
		t.Error("the answer differs from the restored Poster")
	}
	if sameImage(load(t, srv, old.ID).AlbumCover, changed.AlbumCover) {
		t.Error("the saved Album Cover is still the regenerated one")
	}
	checkRegenerated(t, srv, dir, old, got)
}

func TestRegenerateAfterRestoreKeepsTheRestoredParts(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, old := generate(t, srv, `{}`)
	regenerate(t, srv, old.ID, `{"part":"words"}`)
	restore(t, srv, old.ID, mustJSON(t, old))

	resp, got := regenerate(t, srv, old.ID, `{"part":"cover"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if !reflect.DeepEqual(got.Words, old.Words) {
		t.Errorf("words = %+v, want the restored words %+v", got.Words, old.Words)
	}
}

func TestRestoreCallsNoGeminiAndCostsNothing(t *testing.T) {
	fake := gemini.NewFake()
	srv, _ := newServerIn(t, fake, fakeCosts)
	_, old := generate(t, srv, `{}`)
	before := getSpend(t, srv)
	vibes, photos, covers := len(fake.Vibes()), fake.BandPhotoCalls(), fake.AlbumCoverCalls()

	resp, _ := restore(t, srv, old.ID, mustJSON(t, old))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := getSpend(t, srv); got != before {
		t.Errorf("spend = %+v, want it unchanged at %+v", got, before)
	}
	if len(fake.Vibes()) != vibes || fake.BandPhotoCalls() != photos || fake.AlbumCoverCalls() != covers {
		t.Error("restore called Gemini, want no calls")
	}
}

func TestRestoreUsesTheIDInThePath(t *testing.T) {
	srv, dir := newServerIn(t, gemini.NewFake())
	_, a := generate(t, srv, `{}`)
	body := a
	body.ID = "20200101-000000-00000000"

	resp, got := restore(t, srv, a.ID, mustJSON(t, body))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got.ID != a.ID {
		t.Errorf("ID = %q, want the path ID %q", got.ID, a.ID)
	}
	checkRegenerated(t, srv, dir, a, got)
}

func TestRestoreRefusesBadRequests(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, p := generate(t, srv, `{}`)

	noBand := p
	noBand.Band = " "
	shortList := p
	shortList.Album.Tracklist = p.Album.Tracklist[:3]
	noPhoto := p
	noPhoto.BandPhoto = poster.Image{}
	notImage := p
	notImage.AlbumCover.MIMEType = "text/html"
	gif := p
	gif.BandPhoto.MIMEType = "image/gif"

	for _, tc := range []struct {
		name   string
		id     string
		body   []byte
		status int
	}{
		{"unknown ID", "20200101-000000-00000000", mustJSON(t, p), http.StatusNotFound},
		{"not JSON", p.ID, []byte(`{`), http.StatusBadRequest},
		{"no Band name", p.ID, mustJSON(t, noBand), http.StatusBadRequest},
		{"bad Tracklist", p.ID, mustJSON(t, shortList), http.StatusBadRequest},
		{"no Band Photo", p.ID, mustJSON(t, noPhoto), http.StatusBadRequest},
		{"cover not an image", p.ID, mustJSON(t, notImage), http.StatusBadRequest},
		{"photo of a type the store cannot save", p.ID, mustJSON(t, gif), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, _ := restore(t, srv, tc.id, tc.body)
			if resp.StatusCode != tc.status {
				t.Errorf("status = %d, want %d", resp.StatusCode, tc.status)
			}
		})
	}
	if !reflect.DeepEqual(load(t, srv, p.ID), p) {
		t.Error("a refused restore changed the saved Poster")
	}
}

func TestErrorsEndWithAFullStop(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailWords(gemini.ErrBusy, -1)
	srv := newFastServer(t, fake)

	_, msg := errorMessage(t, srv)

	if !strings.HasSuffix(msg, ".") {
		t.Errorf("error = %q, want it to end with a full stop", msg)
	}
}

func TestSignInErrorsGiveTheCommandOnItsOwn(t *testing.T) {
	for _, tc := range []struct {
		err     error
		command string
	}{
		{gemini.ErrNotSignedIn, "gcloud auth application-default login"},
		{gemini.ErrNoProject, "gcloud config set project YOUR_PROJECT_ID"},
	} {
		t.Run(tc.command, func(t *testing.T) {
			fake := gemini.NewFake()
			fake.FailWords(tc.err, -1)
			srv := newFastServer(t, fake)

			resp, err := http.Post(srv.URL+"/api/posters", "application/json", strings.NewReader(`{}`))
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			var body struct {
				Error   string `json:"error"`
				Command string `json:"command"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Command != tc.command {
				t.Errorf("command = %q, want %q", body.Command, tc.command)
			}
			if !strings.HasSuffix(body.Error, tc.command) {
				t.Errorf("error = %q, want it to end with the command", body.Error)
			}
		})
	}
}
