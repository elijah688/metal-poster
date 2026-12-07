// Package store saves Posters on disk. Each Poster has its own folder under
// the root dir (posters/ by default), named by the Poster's ID:
//
//	posters/<id>/words.json
//	posters/<id>/vibe.txt        (only if the Poster has a Vibe)
//	posters/<id>/band-photo.png
//	posters/<id>/album-cover.png
//	posters/<id>/poster.png      (after the page sends the downloaded PNG)
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/elijah688/metal-poster/internal/poster"
)

// ErrNotFound means that no saved Poster has the given ID.
var ErrNotFound = errors.New("no saved Poster has this ID")

const (
	wordsFile  = "words.json"
	vibeFile   = "vibe.txt"
	bandPhoto  = "band-photo"
	albumCover = "album-cover"
	pngFile    = "poster.png"
)

// idPattern is the form that NewID makes. Only IDs of this form are used as
// folder names, so an ID from a request cannot point outside the root.
var idPattern = regexp.MustCompile(`^[0-9]{8}-[0-9]{6}-[0-9a-f]{8}$`)

// Store saves Posters under a root dir.
type Store struct {
	root string
}

// New returns a Store that saves Posters under root. Save makes root if it
// does not exist.
func New(root string) *Store { return &Store{root: root} }

// Create gives p a new ID and saves it.
func (s *Store) Create(p poster.Poster) (poster.Poster, error) {
	id, err := newID()
	if err != nil {
		return poster.Poster{}, err
	}
	p.ID = id
	if err := s.Save(p); err != nil {
		return poster.Poster{}, err
	}
	return p, nil
}

// Save writes the words and both images of p to its folder. It replaces
// what was saved before, so use it again after a part is regenerated.
func (s *Store) Save(p poster.Poster) error {
	dir, err := s.dir(p.ID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("make the Poster folder: %w", err)
	}
	words, err := json.MarshalIndent(p.Words, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, wordsFile), words); err != nil {
		return err
	}
	if err := saveVibe(dir, p.Vibe); err != nil {
		return err
	}
	if err := writeImage(dir, bandPhoto, p.BandPhoto); err != nil {
		return err
	}
	return writeImage(dir, albumCover, p.AlbumCover)
}

// Load reads the saved Poster with the given ID.
func (s *Store) Load(id string) (poster.Poster, error) {
	dir, err := s.dir(id)
	if err != nil {
		return poster.Poster{}, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, wordsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return poster.Poster{}, ErrNotFound
	}
	if err != nil {
		return poster.Poster{}, err
	}
	p := poster.Poster{ID: id}
	if err := json.Unmarshal(raw, &p.Words); err != nil {
		return poster.Poster{}, fmt.Errorf("decode %s: %w", wordsFile, err)
	}
	// A Poster without a Vibe, or one saved before Vibes were kept, has no
	// vibe file.
	vibe, err := os.ReadFile(filepath.Join(dir, vibeFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return poster.Poster{}, err
	}
	p.Vibe = string(vibe)
	if p.BandPhoto, err = readImage(dir, bandPhoto); err != nil {
		return poster.Poster{}, err
	}
	if p.AlbumCover, err = readImage(dir, albumCover); err != nil {
		return poster.Poster{}, err
	}
	return p, nil
}

// SavePNG saves the PNG that the page rendered in the Poster's folder. The
// Poster must be saved already.
func (s *Store) SavePNG(id string, data []byte) error {
	dir, err := s.dir(id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(dir, wordsFile)); errors.Is(err, fs.ErrNotExist) {
		return ErrNotFound
	}
	return writeFile(filepath.Join(dir, pngFile), data)
}

func (s *Store) dir(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", ErrNotFound
	}
	return filepath.Join(s.root, id), nil
}

// newID returns a new ID: the time, so folders sort by age, and a random
// part, so two Posters in the same second do not clash.
func newID() (string, error) {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return time.Now().UTC().Format("20060102-150405") + "-" + hex.EncodeToString(b), nil
}

var extensions = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

func writeImage(dir, name string, img poster.Image) error {
	ext, ok := extensions[img.MIMEType]
	if !ok {
		return fmt.Errorf("save %s: unknown image type %q", name, img.MIMEType)
	}
	// Remove an older copy with another extension.
	old, _ := filepath.Glob(filepath.Join(dir, name+".*"))
	for _, f := range old {
		if filepath.Ext(f) != ext {
			if err := os.Remove(f); err != nil {
				return err
			}
		}
	}
	return writeFile(filepath.Join(dir, name+ext), img.Data)
}

// saveVibe writes the Vibe to its file, or removes the file if there is no
// Vibe.
func saveVibe(dir, vibe string) error {
	path := filepath.Join(dir, vibeFile)
	if vibe == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	return writeFile(path, []byte(vibe))
}

func readImage(dir, name string) (poster.Image, error) {
	for mime, ext := range extensions {
		data, err := os.ReadFile(filepath.Join(dir, name+ext))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return poster.Image{}, err
		}
		return poster.Image{MIMEType: mime, Data: data}, nil
	}
	return poster.Image{}, fmt.Errorf("no saved %s", strings.ReplaceAll(name, "-", " "))
}

// writeFile writes to a temp file and renames it, so a reader never sees a
// half-written file.
func writeFile(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
