// Package web serves the local web API and the built-in page.
package web

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/store"
	"github.com/elijah688/metal-poster/internal/studio"
)

// NewServer returns the app's HTTP handler. It uses g to make Posters and
// saves each Poster in its own folder under postersDir. The options go to
// the Studio.
func NewServer(g gemini.Client, postersDir string, opts ...studio.Option) http.Handler {
	s := &server{studio: studio.New(g, opts...), store: store.New(postersDir)}
	mux := http.NewServeMux()
	mux.Handle("GET /", pageHandler())
	mux.HandleFunc("POST /api/posters", s.generate)
	mux.HandleFunc("GET /api/posters/{id}", s.load)
	mux.HandleFunc("POST /api/posters/{id}/png", s.savePNG)
	return mux
}

func (s *server) load(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Load(r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "No saved Poster has this ID.")
		return
	}
	if err != nil {
		log.Printf("load: %v", err)
		writeError(w, http.StatusInternalServerError, "The Poster could not be loaded: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

type server struct {
	studio *studio.Studio
	store  *store.Store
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
	if p, err = s.store.Create(p); err != nil {
		log.Printf("save: %v", err)
		writeError(w, http.StatusInternalServerError, "The Poster could not be saved: "+err.Error())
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
