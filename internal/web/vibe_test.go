package web_test

import (
	"net/http"
	"testing"

	"github.com/elijah688/metal-poster/internal/gemini"
)

// The Vibe that made a Poster is saved with it, so the page can show it and
// a regenerate uses it again even if the Vibe box changed since.

func TestGenerateSavesTheVibeWithThePoster(t *testing.T) {
	srv := newServer(t, gemini.NewFake())

	resp, p := generate(t, srv, `{"vibe":"  laundromat at 3am  "}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if p.Vibe != "laundromat at 3am" {
		t.Errorf("Vibe = %q, want the trimmed Vibe", p.Vibe)
	}
	if got := load(t, srv, p.ID).Vibe; got != p.Vibe {
		t.Errorf("saved Vibe = %q, want %q", got, p.Vibe)
	}
}

func TestGenerateWithoutAVibeSavesNoVibe(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, p := generate(t, srv, `{}`)

	if got := load(t, srv, p.ID).Vibe; got != "" {
		t.Errorf("saved Vibe = %q, want none", got)
	}
}

func TestRegenerateWordsWithoutAVibeUsesTheSavedVibe(t *testing.T) {
	fake := gemini.NewFake()
	srv := newServer(t, fake)
	_, old := generate(t, srv, `{"vibe":"laundromat at 3am"}`)

	resp, got := regenerate(t, srv, old.ID, `{"part":"words"}`)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if v := fake.Vibes(); len(v) != 2 || v[1] != "laundromat at 3am" {
		t.Errorf("Gemini got Vibes %q, want the saved Vibe on the second call", v)
	}
	if got.Vibe != "laundromat at 3am" {
		t.Errorf("Vibe = %q, want the saved Vibe", got.Vibe)
	}
}

func TestRegenerateWordsWithANewVibeSavesIt(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, old := generate(t, srv, `{"vibe":"laundromat at 3am"}`)

	_, got := regenerate(t, srv, old.ID, `{"part":"words","vibe":"rooftop hail storm"}`)

	if got.Vibe != "rooftop hail storm" {
		t.Errorf("Vibe = %q, want the new Vibe", got.Vibe)
	}
	if saved := load(t, srv, old.ID).Vibe; saved != "rooftop hail storm" {
		t.Errorf("saved Vibe = %q, want the new Vibe", saved)
	}
}

func TestRegenerateAnImageKeepsTheVibe(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, old := generate(t, srv, `{"vibe":"laundromat at 3am"}`)

	_, got := regenerate(t, srv, old.ID, `{"part":"cover","vibe":"rooftop hail storm"}`)

	// The images follow the words, not the Vibe, so the Vibe stays.
	if got.Vibe != "laundromat at 3am" {
		t.Errorf("Vibe = %q, want the Poster's Vibe", got.Vibe)
	}
}

func TestRestorePutsBackTheVibe(t *testing.T) {
	srv := newServer(t, gemini.NewFake())
	_, old := generate(t, srv, `{"vibe":"laundromat at 3am"}`)
	regenerate(t, srv, old.ID, `{"part":"words","vibe":""}`)

	resp, _ := restore(t, srv, old.ID, mustJSON(t, old))

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got := load(t, srv, old.ID).Vibe; got != "laundromat at 3am" {
		t.Errorf("saved Vibe = %q, want the restored Vibe", got)
	}
}
