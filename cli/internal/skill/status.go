package skill

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"github.com/charliek/codelens/cli/internal/version"
	"github.com/charliek/codelens/skills"
)

// What is at a skill's place. These names are part of the JSON output.
const (
	stateManaged   = "managed"   // a directory with CodeLens's marker
	stateMissing   = "missing"   // nothing
	stateUnmanaged = "unmanaged" // something CodeLens didn't write
)

// Installed is the result of Status.
type Installed struct {
	CLI     string   `json:"cli"`
	Version string   `json:"version"`
	Scope   string   `json:"scope"`
	Skills  []Entry  `json:"skills"`
	Update  []string `json:"update"`
	Remove  []string `json:"remove"`
}

// Entry is one skill in Installed. Copy is set when CodeLens manages it.
type Entry struct {
	Skill string `json:"skill"`
	State string `json:"state"`
	Dir   string `json:"dir"`
	Link  string `json:"link,omitempty"`
	*Copy
}

// Copy compares a managed copy with its marker and with this binary.
type Copy struct {
	Version string `json:"installed_version"`
	// Edited is nil, and null in JSON, when nothing shows what was written.
	Edited *bool `json:"edited"`
	// Outdated says that this binary ships other files than it last wrote.
	Outdated bool `json:"outdated"`
}

// Removal is the result of Uninstall.
type Removal struct {
	CLI     string    `json:"cli"`
	Version string    `json:"version"`
	Scope   string    `json:"scope"`
	Skills  []Removed `json:"skills"`
}

// Removed is one skill in a Removal.
type Removed struct {
	Skill  string `json:"skill"`
	Status string `json:"status"`
	Dir    string `json:"dir"`
	Link   string `json:"link,omitempty"`
}

// Summary is the state in a few words.
func (e Entry) Summary() string {
	if e.Copy == nil {
		return e.State
	}
	text := e.Version
	if e.Outdated {
		text += ", outdated"
	}
	if e.Edited == nil {
		text += ", possibly edited"
	} else if *e.Edited {
		text += ", edited"
	}
	return text
}

// place is where one skill goes: its directory and its Claude link.
type place struct {
	name      string
	files     []file
	dir, link *change
	dirPath   string
	linkPath  string // empty unless a link there leads to the directory
}

func places(base string, project bool) ([]place, error) {
	if !filepath.IsAbs(base) {
		return nil, errors.New("an absolute home or working directory is required")
	}
	opts := Options{Base: base, Project: project}
	canonical, err := resolveParent(opts, ".agents")
	if err != nil {
		return nil, err
	}
	// An install without links never looks at .claude, so a layout there that
	// CodeLens can't use must not stand in the way of its own copies.
	claude, claudeErr := resolveParent(opts, ".claude")
	entries, err := skills.Bundle.ReadDir(".")
	if err != nil {
		return nil, err
	}
	var all []place
	for _, entry := range entries {
		p := place{name: entry.Name(), dirPath: filepath.Join(canonical.path, entry.Name())}
		if p.files, err = loadFiles(p.name); err != nil {
			return nil, err
		}
		if p.dir, err = inspect(canonical, p.name); err != nil {
			return nil, err
		}
		p.dir.files = p.files
		p.link = &change{}
		if claudeErr == nil {
			if p.link, err = inspect(claude, p.name); err != nil {
				return nil, err
			}
		}
		if p.link.old != nil {
			link := filepath.Join(claude.path, p.name)
			slot := filepath.Join(canonical.physical, p.name)
			at := Result{Dir: p.dirPath, Link: link}
			if _, ours := existingLink(at, p.link, slot, true, p.dir.old == nil); ours {
				p.linkPath = link
			}
		}
		all = append(all, p)
	}
	return all, nil
}

func scopeName(project bool) string {
	if project {
		return "project"
	}
	return "user"
}

// Status reads what is installed and changes nothing.
func Status(base string, project bool) (Installed, error) {
	all, err := places(base, project)
	if err != nil {
		return Installed{}, err
	}
	r := Installed{
		CLI: "codelens", Version: version.Value, Scope: scopeName(project),
		Update: []string{"codelens", "skill", "install"},
		Remove: []string{"codelens", "skill", "uninstall"},
	}
	linked, present := false, false
	for _, p := range all {
		e := Entry{Skill: p.name, State: stateMissing, Dir: p.dirPath}
		if p.dir.old != nil {
			present = true
			if e.State, e.Copy, err = inspectCopy(p.dirPath, p.files); err != nil {
				return Installed{}, err
			}
			e.Link = p.linkPath
		}
		linked = linked || e.Link != ""
		r.Skills = append(r.Skills, e)
	}
	if project {
		r.Update = append(r.Update, "--project")
		r.Remove = append(r.Remove, "--project")
	}
	// Installing again should leave the links as they are, made or not.
	switch {
	case project && linked:
		r.Update = append(r.Update, "--claude")
	case !project && !linked && present:
		r.Update = append(r.Update, "--no-claude")
	}
	return r, nil
}

// Uninstall removes the copies that CodeLens wrote and the Claude links to
// them. It looks at all of them before it changes any.
func Uninstall(opts Options) (Removal, error) {
	all, err := places(opts.Base, opts.Project)
	if err != nil {
		return Removal{}, err
	}
	r := Removal{CLI: "codelens", Version: version.Value, Scope: scopeName(opts.Project)}
	var changes []*change
	for _, p := range all {
		gone := Removed{Skill: p.name, Status: "absent", Dir: p.dirPath, Link: p.linkPath}
		if p.dir.old != nil {
			if _, err := removable(p.dirPath, p.files, opts.Force); err != nil {
				return Removal{}, err
			}
			p.dir.remove = true
			changes = append(changes, p.dir)
			gone.Status = "removed"
		}
		if p.linkPath != "" {
			p.link.remove = true
			changes = append(changes, p.link)
			gone.Status = "removed"
		}
		r.Skills = append(r.Skills, gone)
	}
	return r, apply(opts, changes, nil)
}

// removable returns an error unless the copy at dir may be removed. Without
// force it returns what is in the copy, so that nothing more than that goes.
// With force the marker alone decides and everything goes, files that can't be
// read too.
func removable(dir string, files []file, force bool) ([]string, error) {
	mark, err := readMarker(dir)
	if err != nil {
		return nil, err
	}
	if mark == nil {
		return nil, fmt.Errorf("%s was not written by codelens, so it stays and nothing was removed", dir)
	}
	if force {
		return nil, nil
	}
	now, paths, err := readTree(dir)
	if err != nil {
		return nil, err
	}
	switch found := compareCopy(mark, now, files); {
	case found.Edited == nil:
		return nil, fmt.Errorf("%s may have been edited since codelens wrote it, use --force to remove it", dir)
	case *found.Edited:
		return nil, fmt.Errorf("%s was edited since codelens wrote it, use --force to remove it", dir)
	}
	return paths, nil
}

// inspectCopy says what is at dir, and how it compares with its marker and
// with what this binary would write.
func inspectCopy(dir string, files []file) (string, *Copy, error) {
	mark, err := readMarker(dir)
	if err != nil {
		return "", nil, err
	}
	if mark == nil {
		return stateUnmanaged, nil, nil
	}
	now, _, err := readTree(dir)
	if err != nil {
		return "", nil, err
	}
	return stateManaged, compareCopy(mark, now, files), nil
}

// readMarker returns the marker of the copy at dir, or nil when CodeLens
// didn't write what is there.
func readMarker(dir string) ([]byte, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, nil
	}
	mark, _, err := readRegular(filepath.Join(dir, marker), syscall.O_NOFOLLOW)
	if errors.Is(err, fs.ErrPermission) {
		return nil, err
	}
	if err != nil || !ownMarker(mark) {
		return nil, nil
	}
	return mark, nil
}

// compareCopy compares a copy, which has the fingerprint now, with its marker
// and with files, which this binary would write.
func compareCopy(mark []byte, now string, files []file) *Copy {
	ours := ""
	for _, f := range files {
		if f.name == marker {
			ours = markedFingerprint(f.data)
		}
	}
	wrote := markedFingerprint(mark)
	head, _, _ := strings.Cut(string(mark), "\n")
	found := &Copy{Version: strings.TrimSuffix(strings.TrimPrefix(head, markerPrefix), ")")}
	switch {
	case wrote != "":
		edited := now != wrote
		found.Edited, found.Outdated = &edited, wrote != ours
	case now == ours:
		found.Edited = new(bool)
	default:
		found.Outdated = true
	}
	return found
}

// The marker's last line fingerprints the files written beside it. It ends
// like the first line does, because earlier versions check how a marker ends.
var fingerprintRE = regexp.MustCompile(`(?m)^files sha256 \(([0-9a-f]{64})\)$`)

func fingerprintLine(sum string) string { return "files sha256 (" + sum + ")\n" }

func markedFingerprint(mark []byte) string {
	if m := fingerprintRE.FindSubmatch(mark); m != nil {
		return string(m[1])
	}
	return ""
}

// fingerprint is the SHA-256 of what sha256sum prints for the files, in the
// order of their paths. Other CLIs and skills managers compute the same one.
func fingerprint(sums map[string][sha256.Size]byte) string {
	var lines bytes.Buffer
	for _, name := range slices.Sorted(maps.Keys(sums)) {
		fmt.Fprintf(&lines, "%x  %s\n", sums[name], name)
	}
	return fmt.Sprintf("%x", sha256.Sum256(lines.Bytes()))
}

// readTree returns the fingerprint of the files under root, or "" when
// something there is not a plain file that CodeLens could have written. paths
// is everything it found, relative to root and with root itself as ".", each
// directory before what it holds.
func readTree(root string) (sum string, paths []string, err error) {
	sums := make(map[string][sha256.Size]byte)
	foreign := errors.New("not a plain file")
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		paths = append(paths, name)
		if entry.IsDir() || name == marker || (entry.Name() == ".DS_Store" && entry.Type().IsRegular()) {
			return nil
		}
		data, _, err := readRegular(path, syscall.O_NOFOLLOW)
		if errors.Is(err, fs.ErrPermission) {
			return err
		}
		if err != nil {
			return foreign
		}
		sums[filepath.ToSlash(name)] = sha256.Sum256(data)
		return nil
	})
	if errors.Is(err, foreign) {
		return "", nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	return fingerprint(sums), paths, nil
}
