// Package skill installs the embedded CodeLens skills without starting a server.
package skill

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/charliek/codelens/cli/internal/version"
	"github.com/charliek/codelens/skills"
)

type Options struct {
	Base                 string // absolute HOME or working directory
	Project, Link, Force bool
}

type Report struct {
	Skills []Result `json:"skills"`
	Note   string   `json:"note,omitempty"`
}

type Result struct {
	Skill   string   `json:"skill"`
	Version string   `json:"version"`
	Scope   string   `json:"scope"`
	Status  string   `json:"status"`
	Dir     string   `json:"dir"`
	Link    string   `json:"link,omitempty"`
	Target  string   `json:"target,omitempty"`
	Files   []string `json:"files"`
}

type parent struct {
	path, physical string
}

func resolveParent(opts Options, dot string) (parent, error) {
	p := parent{path: filepath.Join(opts.Base, dot, "skills")}
	real, err := filepath.EvalSymlinks(opts.Base)
	if err != nil {
		return p, err
	}
	for _, part := range []string{dot, "skills"} {
		real = filepath.Join(real, part)
		info, err := os.Lstat(real)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return p, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			if opts.Project {
				return p, fmt.Errorf("refusing symlinked project parent %s", real)
			}
			real, err = filepath.EvalSymlinks(real)
			if err != nil {
				return p, err
			}
			info, err = os.Stat(real)
			if err != nil {
				return p, err
			}
		}
		if !info.IsDir() {
			return p, fmt.Errorf("%s is not a directory", real)
		}
	}
	p.physical = real
	return p, nil
}

// Compare parents, never the leaf link (which should point at the skill).
func overlaps(a, b parent) bool {
	ai, ae := os.Stat(a.physical)
	bi, be := os.Stat(b.physical)
	if ae == nil && be == nil && os.SameFile(ai, bi) {
		return true
	}
	ab, errA := filepath.Rel(a.physical, b.physical)
	ba, errB := filepath.Rel(b.physical, a.physical)
	return errA != nil || errB != nil || filepath.IsLocal(ab) || filepath.IsLocal(ba)
}

func Install(opts Options) (Report, error) {
	if !filepath.IsAbs(opts.Base) {
		return Report{}, errors.New("installation requires an absolute home or working directory")
	}
	canonical, err := resolveParent(opts, ".agents")
	if err != nil {
		return Report{}, err
	}
	var claude parent
	if opts.Link {
		claude, err = resolveParent(opts, ".claude")
		if err != nil {
			return Report{}, err
		}
		if overlaps(canonical, claude) {
			return Report{}, errors.New("overlapping skill directories, use --no-claude")
		}
	}

	entries, err := skills.Bundle.ReadDir(".")
	if err != nil {
		return Report{}, err
	}
	var report Report
	var changes []*change
	for _, entry := range entries {
		result, pending, err := plan(opts, canonical, claude, entry.Name())
		if err != nil {
			return Report{}, err
		}
		report.Skills = append(report.Skills, result)
		changes = append(changes, pending...)
	}
	if err := apply(opts, changes, report.Skills); err != nil {
		return Report{}, err
	}
	if opts.Link && !opts.Project && pluginEnabled(opts.Base) {
		report.Note = "Claude Code also has the codelens plugin enabled. To avoid duplicates, remove the listed links and use --no-claude on future installs, or uninstall the plugin."
	}
	return report, nil
}

func plan(opts Options, canonical, claude parent, name string) (Result, []*change, error) {
	r := Result{Skill: name, Version: version.Value, Scope: "user", Dir: filepath.Join(canonical.path, name)}
	if opts.Project {
		r.Scope = "project"
	}
	files, err := loadFiles(name)
	if err != nil {
		return r, nil, err
	}
	for _, f := range files {
		if f.name != marker {
			r.Files = append(r.Files, f.name)
		}
	}

	dir, err := inspect(canonical, name)
	if err != nil {
		return r, nil, err
	}
	dir.files = files
	var pending []*change
	managed, identical := false, false
	if dir.old != nil && dir.old.IsDir() {
		managed, identical, err = compare(r.Dir, files)
		if err != nil && !opts.Force {
			return r, nil, err
		}
	}
	if dir.old != nil && !managed && !opts.Force {
		return r, nil, fmt.Errorf("%s is unmanaged or contains unexpected files, use --force to replace it", r.Dir)
	}
	if !identical {
		pending = append(pending, dir)
	}

	fresh := dir.old == nil
	if opts.Link {
		link, err := inspect(claude, name)
		if err != nil {
			return r, nil, err
		}
		r.Link = filepath.Join(claude.path, name)
		slot := filepath.Join(canonical.physical, name)
		r.Target, err = filepath.Rel(claude.physical, slot)
		if err != nil {
			return r, nil, err
		}
		link.target = r.Target
		if link.old != nil {
			fresh = false
			target, owned := existingLink(r, link, slot, managed, dir.old == nil)
			if !owned && !opts.Force {
				return r, nil, fmt.Errorf("%s is not a managed link, use --force to replace it", r.Link)
			}
			if !owned || target != r.Target {
				pending = append(pending, link)
			}
		} else {
			pending = append(pending, link)
		}
	}

	switch {
	case fresh:
		r.Status = "installed"
	case len(pending) > 0:
		r.Status = "updated"
	default:
		r.Status = "unchanged"
	}
	return r, pending, nil
}

// A dangling link left by deleting the canonical directory is recoverable
// only when its target is the exact slot this installation will populate.
func existingLink(r Result, link *change, slot string, managed, missing bool) (string, bool) {
	if link.old.Mode()&fs.ModeSymlink == 0 {
		return "", false
	}
	target, err := os.Readlink(r.Link)
	if err != nil {
		return "", false
	}
	if missing {
		return target, targetsSlot(link.parent.physical, target, slot)
	}
	return target, managed && sameDirectory(r.Link, r.Dir)
}

func sameDirectory(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil || !ai.IsDir() {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && os.SameFile(ai, bi)
}

func targetsSlot(parent, target, slot string) bool {
	// Never clean away a non-existent or symlinked intermediate component.
	if filepath.Clean(target) != target {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(parent, target)
	}
	if target == slot {
		return true
	}
	real, err := filepath.EvalSymlinks(filepath.Dir(target))
	return err == nil && filepath.Join(real, filepath.Base(target)) == slot
}
