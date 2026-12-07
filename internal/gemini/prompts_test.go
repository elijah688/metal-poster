package gemini

import (
	"strings"
	"testing"

	"github.com/elijah688/metal-poster/internal/poster"
)

// ADR-0001: the page sets all text, so Gemini must paint none.
func TestImagePromptsAskForNoTextLettersOrLogos(t *testing.T) {
	w := poster.Words{Band: "Rust Hymnal", Album: poster.Album{Title: "Static Communion"}}
	for name, prompt := range map[string]string{
		"Band Photo":  bandPhotoPrompt(w),
		"Album Cover": albumCoverPrompt(w),
	} {
		p := strings.ToLower(prompt)
		for _, want := range []string{"no text", "no letters", "no logos"} {
			if !strings.Contains(p, want) {
				t.Errorf("%s prompt does not say %q:\n%s", name, want, prompt)
			}
		}
	}
}
