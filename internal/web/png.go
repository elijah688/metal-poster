package web

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"

	"github.com/elijah688/metal-poster/internal/store"
)

// The page renders the Poster at this size (2:3).
const (
	pngWidth  = 2400
	pngHeight = 3600
	maxPNG    = 64 << 20 // bytes
)

// savePNG keeps a copy of the PNG that the page rendered and downloaded, in
// the Poster's folder.
func (s *server) savePNG(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPNG))
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "The PNG is too large.")
		return
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		writeError(w, http.StatusBadRequest, "The body is not a PNG.")
		return
	}
	if cfg.Width != pngWidth || cfg.Height != pngHeight {
		writeError(w, http.StatusBadRequest,
			fmt.Sprintf("The PNG is %d×%d. It must be %d×%d.", cfg.Width, cfg.Height, pngWidth, pngHeight))
		return
	}
	err = s.store.SavePNG(r.PathValue("id"), data)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "No saved Poster has this ID.")
		return
	}
	if err != nil {
		log.Printf("save png: %v", err)
		writeError(w, http.StatusInternalServerError, "The PNG could not be saved: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
