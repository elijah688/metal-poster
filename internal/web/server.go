// Package web serves the local web API and the built-in page.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/elijah688/metal-poster/internal/gemini"
	"github.com/elijah688/metal-poster/internal/poster"
	"github.com/elijah688/metal-poster/internal/spend"
	"github.com/elijah688/metal-poster/internal/store"
	"github.com/elijah688/metal-poster/internal/studio"
)

// NewServer returns the app's HTTP handler. It uses g to make Posters and
// saves each Poster in its own folder under postersDir. It keeps today's
// estimated spend in postersDir/spend.json, unless WithLedger says
// otherwise.
func NewServer(g gemini.Client, postersDir string, opts ...Option) http.Handler {
	c := config{
		ledger: filepath.Join(postersDir, "spend.json"),
		now:    time.Now,
		costs:  spend.DefaultCosts,
	}
	for _, o := range opts {
		o(&c)
	}
	ledger := spend.NewLedger(c.ledger, c.now)
	s := &server{
		// Meter the raw client, so each billed try is counted.
		studio: studio.New(spend.Metered(g, ledger, c.costs), c.studio...),
		store:  store.New(postersDir),
		ledger: ledger,
		costs:  c.costs,
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", pageHandler())
	mux.HandleFunc("POST /api/posters", s.generate)
	mux.HandleFunc("GET /api/posters/{id}", s.load)
	mux.HandleFunc("PUT /api/posters/{id}", s.restore)
	mux.HandleFunc("POST /api/posters/{id}/png", s.savePNG)
	mux.HandleFunc("POST /api/posters/{id}/regenerate", s.regenerate)
	mux.HandleFunc("GET /api/spend", s.spend)
	return mux
}

func (s *server) load(w http.ResponseWriter, r *http.Request) {
	if p, ok := s.loadPoster(w, r); ok {
		writeJSON(w, http.StatusOK, p)
	}
}

// loadPoster loads the saved Poster that the request's {id} names. If it
// cannot, it writes the error to w and ok is false.
func (s *server) loadPoster(w http.ResponseWriter, r *http.Request) (p poster.Poster, ok bool) {
	p, err := s.store.Load(r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "No saved Poster has this ID.")
		return p, false
	}
	if err != nil {
		log.Printf("load: %v", err)
		writeError(w, http.StatusInternalServerError, "The Poster could not be loaded: "+err.Error())
		return p, false
	}
	return p, true
}

// maxPoster caps the body of PUT /api/posters/{id}: the words and two
// images, base64 in JSON.
const maxPoster = 64 << 20 // bytes

// restore saves the Poster in the body in place of the saved Poster with
// the path's {id}. The page's Undo uses it to put back the Poster it showed
// before a regenerate. It calls no Gemini, so it costs nothing. The path ID
// wins over any ID in the body, and only a Poster that exists is replaced.
func (s *server) restore(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.loadPoster(w, r); !ok {
		return
	}
	var p poster.Poster
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxPoster)).Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "The request body is not a valid Poster.")
		return
	}
	p.ID = r.PathValue("id")
	if msg := checkPoster(p); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}
	if err := s.store.Save(p); err != nil {
		log.Printf("restore: %v", err)
		writeError(w, http.StatusInternalServerError, "The Poster could not be saved: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// imageTypes are the image types that the store can save.
var imageTypes = map[string]bool{"image/png": true, "image/jpeg": true, "image/webp": true}

// checkPoster returns a message for the user if p is not a whole Poster,
// or "" if it is.
func checkPoster(p poster.Poster) string {
	if strings.TrimSpace(p.Band) == "" || strings.TrimSpace(p.Album.Title) == "" {
		return "The Poster has no Band name or no Album title."
	}
	if err := p.Album.Check(); err != nil {
		return sentence(err.Error())
	}
	for _, img := range []poster.Image{p.BandPhoto, p.AlbumCover} {
		if len(img.Data) == 0 || !imageTypes[img.MIMEType] {
			return "The Poster is missing its Band Photo or its Album Cover."
		}
	}
	return ""
}

type server struct {
	studio *studio.Studio
	store  *store.Store
	ledger *spend.Ledger
	costs  spend.Costs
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
	vibe := strings.TrimSpace(req.Vibe)
	s.makePoster(w, r, s.costs.Poster(),
		func(ctx context.Context) (poster.Poster, error) {
			p, err := s.studio.Generate(ctx, vibe)
			p.Vibe = vibe
			return p, err
		},
		s.store.Create)
}

type regenerateRequest struct {
	// Part is one of studio.PartNames.
	Part studio.Part `json:"part"`
	// Vibe optionally steers new words. Without it, new words use the Vibe
	// saved with the Poster. A Vibe given for new words is saved in its
	// place.
	Vibe *string `json:"vibe"`
}

func (s *server) regenerate(w http.ResponseWriter, r *http.Request) {
	var req regenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "The request body is not valid JSON.")
		return
	}
	if !req.Part.Valid() {
		writeError(w, http.StatusBadRequest, "The part must be "+studio.PartNames()+".")
		return
	}
	old, ok := s.loadPoster(w, r)
	if !ok {
		return
	}
	cost := s.costs.Image
	if req.Part == studio.PartWords {
		cost = s.costs.Words
	}
	vibe := old.Vibe
	if req.Vibe != nil {
		vibe = strings.TrimSpace(*req.Vibe)
	}
	s.makePoster(w, r, cost,
		func(ctx context.Context) (poster.Poster, error) {
			p, err := s.studio.Regenerate(ctx, old, req.Part, vibe)
			if req.Part == studio.PartWords {
				p.Vibe = vibe
			}
			return p, err
		},
		func(p poster.Poster) (poster.Poster, error) { return p, s.store.Save(p) })
}

// makePoster is the one way to Gemini: generate and regenerate both come
// through here. It runs job, which calls Gemini, saves the result with save
// and writes the saved Poster to w.
//
// cost is the job's estimated cost. If today's spend plus cost would pass
// DailyLimit, it refuses the request before Gemini is called.
func (s *server) makePoster(w http.ResponseWriter, r *http.Request, cost spend.Cents,
	job func(context.Context) (poster.Poster, error),
	save func(poster.Poster) (poster.Poster, error),
) {
	release, ok := s.reserve(w, cost)
	if !ok {
		return
	}
	defer release()
	p, err := job(r.Context())
	if err != nil {
		log.Printf("gemini: %v", err)
		status, msg, command := explain(err)
		writeJSON(w, status, errorBody{Error: msg, Command: command})
		return
	}
	if p, err = save(p); err != nil {
		log.Printf("save: %v", err)
		writeError(w, http.StatusInternalServerError, "The Poster could not be saved: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// explain turns a Studio error into an HTTP status and a message for the
// user. The known Google Cloud problems say what to do; others say what
// failed. When the fix is a command to run, command is that command alone,
// so the page can show it ready to copy; the message ends with it too.
func explain(err error) (status int, msg, command string) {
	known := gemini.Known(err)
	switch known {
	case nil:
		return http.StatusBadGateway, sentence("Gemini could not make the Poster: " + err.Error()), ""
	case gemini.ErrNotSignedIn:
		return http.StatusUnauthorized, capitalize(known.Error()), commands[known]
	case gemini.ErrBusy:
		return http.StatusServiceUnavailable, sentence(known.Error()), ""
	default:
		return http.StatusInternalServerError, capitalize(known.Error()), commands[known]
	}
}

// commands are the fixes that the known errors tell the user to run. Each
// error's text ends with its command, so it gets no full stop.
var commands = map[error]string{
	gemini.ErrNotSignedIn: "gcloud auth application-default login",
	gemini.ErrNoProject:   "gcloud config set project YOUR_PROJECT_ID",
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// sentence capitalizes s and ends it with a full stop if it has no end
// mark, so the page can put another sentence after it.
func sentence(s string) string {
	s = capitalize(strings.TrimSpace(s))
	if s == "" || strings.ContainsAny(s[len(s)-1:], ".!?") {
		return s
	}
	return s + "."
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// errorBody is the JSON body of every error answer.
type errorBody struct {
	Error string `json:"error"`
	// Command is a command that fixes the error, if there is one.
	Command string `json:"command,omitempty"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}
