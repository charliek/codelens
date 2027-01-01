package skill

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/charliek/codelens/cli/internal/version"
	"github.com/charliek/codelens/skills"
)

const marker = ".codelens-managed"
const markerPrefix = "managed by codelens skill install ("

type file struct {
	name string
	data []byte
	mode fs.FileMode
}

func loadFiles(name string) ([]file, error) {
	var files []file
	err := fs.WalkDir(skills.Bundle, name, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := skills.Bundle.ReadFile(path)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path, name+"/")
		mode := fs.FileMode(0o644)
		// embed.FS does not preserve the executable bit.
		if strings.HasPrefix(rel, "scripts/") {
			mode = 0o755
		}
		files = append(files, file{rel, data, mode})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sums := make(map[string][sha256.Size]byte)
	for _, f := range files {
		sums[f.name] = sha256.Sum256(f.data)
	}
	mark := markerPrefix + version.Value + ")\n" + fingerprintLine(fingerprint(sums))
	return append(files, file{marker, []byte(mark), 0o644}), nil
}

func ownMarker(data []byte) bool {
	return bytes.HasPrefix(data, []byte(markerPrefix)) && bytes.HasSuffix(data, []byte(")\n"))
}

// compare accepts missing or outdated bundled files in a marked installation,
// but any unknown entry (including an empty directory) requires explicit force.
func compare(dir string, files []file) (managed, identical bool, err error) {
	expected := make(map[string]file)
	for _, f := range files {
		expected[f.name] = f
		for p := filepath.Dir(f.name); p != "."; p = filepath.Dir(p) {
			expected[p] = file{mode: fs.ModeDir}
		}
	}
	identical = true
	unmanaged := errors.New("unmanaged entry")
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		f, ok := expected[rel]
		if !ok || d.Type() != f.mode.Type() {
			return unmanaged
		}
		delete(expected, rel)
		if d.IsDir() {
			return nil
		}
		data, mode, err := readRegular(path, syscall.O_NOFOLLOW)
		if err != nil {
			return err
		}
		if rel == marker {
			managed = ownMarker(data)
		}
		if !bytes.Equal(data, f.data) || mode&0o100 != f.mode&0o100 {
			identical = false
		}
		return nil
	})
	if errors.Is(err, unmanaged) {
		return false, false, nil
	}
	return managed && err == nil, managed && err == nil && identical && len(expected) == 0, err
}

func readRegular(path string, flags int) ([]byte, fs.FileMode, error) {
	const limit = 1 << 20
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK|flags, 0)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, 0, fmt.Errorf("%s must be a regular file at most %d bytes", path, limit)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(data) > limit {
		return nil, 0, fmt.Errorf("%s exceeds %d bytes", path, limit)
	}
	return data, info.Mode(), err
}

func pluginEnabled(home string) bool {
	data, _, err := readRegular(filepath.Join(home, ".claude", "settings.json"), 0)
	if err != nil {
		return false
	}
	var config struct {
		EnabledPlugins map[string]bool `json:"enabledPlugins"`
	}
	if json.Unmarshal(data, &config) != nil {
		return false
	}
	for key, enabled := range config.EnabledPlugins {
		if name, _, _ := strings.Cut(key, "@"); enabled && name == "codelens" {
			return true
		}
	}
	return false
}
