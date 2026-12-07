// Package web serves the local web API and the built-in page.
package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/studio"
)

// NewServer returns the app's HTTP handler. It uses g to make Posters.
// The options go to the Studio.
func NewServer(g gemini.Client, opts ...studio.Option) http.Handler {
	s := &server{studio: studio.New(g, opts...)}
	mux := http.NewServeMux()
	mux.Handle("GET /", pageHandler())
	mux.HandleFunc("POST /api/posters", s.generate)
	return mux
}

type server struct {
	studio *studio.Studio
}

type generateRequest struct {
	Vibe string `json:"vibe"`
}

func (s *server) generate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "The request body is not valid JSON.")
		return
	}
	p, err := s.studio.Generate(r.Context(), req.Vibe)
	if err != nil {
		log.Printf("generate: %v", err)
		status, msg := explain(err)
		writeError(w, status, msg)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// explain turns a Studio error into an HTTP status and a message for the
// user. The known Google Cloud problems say what to do; others say what
// failed.
func explain(err error) (int, string) {
	for _, known := range []struct {
		err    error
		status int
	}{
		{gemini.ErrNotSignedIn, http.StatusUnauthorized},
		{gemini.ErrNoProject, http.StatusInternalServerError},
		{gemini.ErrBusy, http.StatusServiceUnavailable},
	} {
		if errors.Is(err, known.err) {
			return known.status, capitalize(known.err.Error())
		}
	}
	return http.StatusBadGateway, "Gemini could not make the Poster: " + err.Error()
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
