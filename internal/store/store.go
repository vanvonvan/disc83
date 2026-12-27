// Package store keeps the settings, the purse and the machine in one JSON file.
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/vanvonvan/disc83/internal/machine"
)

// Pocket is the money a player begins with, in pfennigs.
const Pocket = 2000

// Data is everything that is saved.
type Data struct {
	Version    int                 `json:"version"`
	Volume     float64             `json:"volume"` // 0 to 1
	Muted      bool                `json:"muted"`
	Fullscreen bool                `json:"fullscreen"`
	Width      int                 `json:"width,omitempty"`
	Height     int                 `json:"height,omitempty"`
	Controls   map[string][]string `json:"controls,omitempty"`
	Purse      int                 `json:"purse"`   // pfennigs in the pocket
	Fetched    int                 `json:"fetched"` // how often new money was fetched
	Machine    *machine.Machine    `json:"machine,omitempty"`
}

const version = 1

// Store is the saved data and where it lives.
type Store struct {
	Data
	path string
}

// Path returns where the file is kept. DISC83_DATA overrides the folder.
func Path() (string, error) {
	if dir := os.Getenv("DISC83_DATA"); dir != "" {
		return filepath.Join(dir, "disc83.json"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Disc83", "disc83.json"), nil
}

// Fresh returns a store with default settings that saves to path ("" never saves).
func Fresh(path string) *Store {
	return &Store{path: path, Data: Data{Version: version, Volume: 0.8, Purse: Pocket}}
}

// Open reads the file. It always returns a usable store. A damaged file is
// set aside, not deleted, and the error says so in plain words.
func Open(path string) (*Store, error) {
	s := Fresh(path)
	if path == "" {
		return s, nil
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.path = ""
		return s, errors.New("Your saved game can't be read, so nothing will be saved this time.")
	}
	if err := json.Unmarshal(raw, &s.Data); err != nil {
		s = Fresh(path)
		if os.Rename(path, path+".damaged") != nil {
			s.path = ""
		}
		return s, errors.New("Your saved game was damaged, so you start fresh. The old file was kept beside the new one.")
	}
	if s.Version > version {
		s = Fresh("")
		return s, fmt.Errorf("Your saved game is from a newer version. It won't be changed.")
	}
	s.Version = version
	if !(s.Volume >= 0 && s.Volume <= 1) {
		s.Volume = 0.8
	}
	if s.Width < 0 || s.Height < 0 || s.Width > 20000 || s.Height > 20000 {
		s.Width, s.Height = 0, 0
	}
	s.Purse = min(max(s.Purse, 0), 100000000) / 10 * 10
	s.Fetched = max(s.Fetched, 0)
	return s, nil
}

// Save writes the file. It writes a new file and swaps it in, so a crash
// can't leave half a file behind.
func (s *Store) Save() error {
	if s.path == "" {
		return nil
	}
	raw, err := json.Marshal(s.Data)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".new"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
