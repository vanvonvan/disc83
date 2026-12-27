package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vanvonvan/disc83/internal/machine"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "disc83.json")
	s, err := Open(path)
	if err != nil || s.Purse != Pocket || s.Volume != 0.8 {
		t.Fatalf("a first start gives %+v, %v", s.Data, err)
	}
	s.Purse, s.Muted, s.Machine = 1230, true, machine.New(1)
	s.Machine.Insert(200)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	got, err := Open(path)
	if err != nil || got.Purse != 1230 || !got.Muted || got.Machine.Credit != 200 {
		t.Errorf("loaded %+v, %v", got.Data, err)
	}
}

func TestBadFiles(t *testing.T) {
	for name, raw := range map[string]string{"cut": `{"purse":12`, "empty": "", "wrong kind": `{"purse":"much"}`} {
		path := filepath.Join(t.TempDir(), "disc83.json")
		os.WriteFile(path, []byte(raw), 0o644)
		s, err := Open(path)
		if err == nil || s.Purse != Pocket {
			t.Errorf("%s: %+v, %v", name, s.Data, err)
		}
		if _, err := os.Stat(path + ".damaged"); err != nil {
			t.Errorf("%s: the damaged file wasn't kept", name)
		}
	}
	path := filepath.Join(t.TempDir(), "disc83.json")
	os.WriteFile(path, []byte(`{"version":1,"purse":-50,"volume":7,"width":-3}`), 0o644)
	if s, err := Open(path); err != nil || s.Purse != 0 || s.Volume != 0.8 || s.Width != 0 {
		t.Errorf("odd values: %+v, %v", s.Data, err)
	}
	newer := `{"version":9,"purse":77}`
	os.WriteFile(path, []byte(newer), 0o644)
	s, err := Open(path)
	if err == nil {
		t.Error("no word about a newer file")
	}
	s.Save()
	if raw, _ := os.ReadFile(path); string(raw) != newer {
		t.Error("a newer file was overwritten")
	}
}
