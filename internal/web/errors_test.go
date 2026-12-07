package web_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/studio"
	"github.com/elijah688/metal-poster/internal/web"
)

// fastRetry keeps the busy tests quick.
var fastRetry = studio.WithRetry(gemini.Retry{Attempts: 4, First: time.Millisecond, Max: 2 * time.Millisecond})

func newFastServer(t *testing.T, g gemini.Client) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(web.NewServer(g, t.TempDir(), fastRetry))
	t.Cleanup(srv.Close)
	return srv
}

func errorMessage(t *testing.T, srv *httptest.Server) (int, string) {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/posters", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("POST /api/posters: %v", err)
	}
	defer resp.Body.Close()
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return resp.StatusCode, body.Error
}

func TestGenerateRetriesWhenGeminiIsBusy(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailWords(gemini.ErrBusy, 2)
	srv := newFastServer(t, fake)

	resp, p := generate(t, srv, `{}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if p.Band == "" {
		t.Error("Poster has no Band name")
	}
	if got := len(fake.Vibes()); got != 3 {
		t.Errorf("Gemini got %d Words calls, want 3 (2 busy, then OK)", got)
	}
}

func TestGenerateGivesUpWhenGeminiStaysBusy(t *testing.T) {
	fake := gemini.NewFake()
	fake.FailWords(gemini.ErrBusy, -1)
	srv := newFastServer(t, fake)

	status, msg := errorMessage(t, srv)

	if status != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", status)
	}
	if !strings.Contains(msg, "busy") {
		t.Errorf("error = %q, want it to say Gemini is busy", msg)
	}
	if got := len(fake.Vibes()); got != 4 {
		t.Errorf("Gemini got %d Words calls, want 4 (the retry limit)", got)
	}
}

func TestGenerateTellsTheUserHowToSignIn(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		command string
	}{
		{"not signed in", gemini.ErrNotSignedIn, http.StatusUnauthorized, "gcloud auth application-default login"},
		{"no project", gemini.ErrNoProject, http.StatusInternalServerError, "gcloud config set project"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := gemini.NewFake()
			fake.FailWords(fmt.Errorf("start Vertex AI: %w", tc.err), -1)
			srv := newFastServer(t, fake)

			status, msg := errorMessage(t, srv)

			if status != tc.status {
				t.Errorf("status = %d, want %d", status, tc.status)
			}
			if !strings.Contains(msg, tc.command) {
				t.Errorf("error = %q, want it to name %q", msg, tc.command)
			}
			if got := len(fake.Vibes()); got != 1 {
				t.Errorf("Gemini got %d Words calls, want 1 (no retry)", got)
			}
		})
	}
}
