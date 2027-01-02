package skill

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// A change replaces one leaf, either a directory of files or a relative link,
// or takes it away.
// All rename operations are relative to the physical parent of skills/, keeping
// staged entries and backups out of the directories scanned by agent hosts.
type change struct {
	parent parent
	leaf   string
	old    fs.FileInfo
	files  []file
	target string
	remove bool

	root             *os.Root
	temp             string
	moved, installed bool
	// checked is all that a removal may delete of the copy it moved: what its
	// last look found there. Nil means everything.
	checked []string
}

func inspect(p parent, name string) (*change, error) {
	info, err := os.Lstat(filepath.Join(p.path, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return &change{parent: p, leaf: filepath.Join(filepath.Base(p.physical), name), old: info}, nil
}

func openParent(opts Options, p parent) (*os.Root, error) {
	if opts.Project {
		// Confine writes to the checkout even if a parent is swapped after preflight.
		base, err := os.OpenRoot(opts.Base)
		if err != nil {
			return nil, err
		}
		defer func() { _ = base.Close() }()
		dot := filepath.Base(filepath.Dir(p.path))
		if err := base.MkdirAll(filepath.Join(dot, "skills"), 0o755); err != nil {
			return nil, err
		}
		return base.OpenRoot(dot)
	}
	if err := os.MkdirAll(p.physical, 0o755); err != nil {
		return nil, err
	}
	return os.OpenRoot(filepath.Dir(p.physical))
}

func apply(opts Options, changes []*change, results []Result) (err error) {
	if len(changes) == 0 {
		return nil
	}
	roots := make(map[parent]*os.Root)
	defer func() {
		for _, root := range roots {
			_ = root.Close()
		}
	}()
	for _, c := range changes {
		if roots[c.parent] == nil {
			root, err := openParent(opts, c.parent)
			if err != nil {
				return err
			}
			roots[c.parent] = root
		}
		c.root = roots[c.parent]
		c.temp = ".codelens-install-" + rand.Text()
		if err := c.root.Mkdir(c.temp, 0o700); err != nil {
			return err
		}
		defer func() {
			// Never delete the last copy of a destination we failed to restore.
			if !c.moved {
				if cleanupErr := c.cleanUp(); cleanupErr != nil {
					err = errors.Join(err, fmt.Errorf("cleanup %s: %w", filepath.Join(c.root.Name(), c.temp), cleanupErr))
				}
			}
		}()
		if err := c.stage(); err != nil {
			return err
		}
	}

	if err := commit(changes, results, opts.Force); err != nil {
		return err
	}
	// All destinations have been verified. Backups are now safe to delete.
	for _, c := range changes {
		c.moved = false
	}
	return nil
}

func (c *change) stage() error {
	if c.remove {
		return nil
	}
	next := filepath.Join(c.temp, "new")
	if c.target != "" {
		return c.root.Symlink(c.target, next)
	}
	for _, f := range c.files {
		path := filepath.Join(next, f.name)
		if err := c.root.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := c.root.WriteFile(path, f.data, f.mode); err != nil {
			return err
		}
	}
	return nil
}

func commit(changes []*change, results []Result, force bool) (err error) {
	defer func() {
		if err != nil {
			for i := len(changes) - 1; i >= 0; i-- {
				err = errors.Join(err, changes[i].rollback())
			}
		}
	}()
	for _, c := range changes {
		current, err := c.root.Lstat(c.leaf)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if (current == nil) != (c.old == nil) || (current != nil && !os.SameFile(current, c.old)) {
			return fmt.Errorf("%s changed meanwhile, retry", c.leaf)
		}
		if current != nil {
			backup := filepath.Join(c.temp, "old")
			if err := c.root.Rename(c.leaf, backup); err != nil {
				return err
			}
			c.moved = true
			moved, err := c.root.Lstat(backup)
			if err != nil {
				return err
			}
			if !os.SameFile(current, moved) {
				return fmt.Errorf("%s changed during backup, retry", c.leaf)
			}
			// Directory identity alone cannot detect files added during staging.
			// Check the actual backup while rollback can still restore it.
			switch {
			case c.remove && current.IsDir():
				c.checked, err = removable(filepath.Join(c.root.Name(), backup), c.files, force)
				if err != nil {
					return fmt.Errorf("%s changed while it was being removed", c.leaf)
				}
			case !force && current.IsDir():
				managed, _, err := compare(filepath.Join(c.root.Name(), backup), c.files)
				if err != nil {
					return fmt.Errorf("recheck %s: %w", c.leaf, err)
				}
				if !managed {
					return fmt.Errorf("%s changed during install, refusing to replace unmanaged files", c.leaf)
				}
			}
		}
		if c.remove {
			continue
		}
		if err := c.root.Rename(filepath.Join(c.temp, "new"), c.leaf); err != nil {
			return err
		}
		c.installed = true
	}
	for _, result := range results {
		if result.Link != "" && !sameDirectory(result.Link, result.Dir) {
			return fmt.Errorf("verify %s: does not resolve to %s", result.Link, result.Dir)
		}
	}
	return nil
}

// cleanUp deletes the workspace. A program that still has the moved copy open
// can add a file to it after the last look. Deleting only what was seen then
// leaves that file, because its directory isn't empty.
func (c *change) cleanUp() error {
	if c.checked == nil {
		return c.root.RemoveAll(c.temp)
	}
	// A root of its own, so that nothing swapped for a symlink in there leads
	// out of the copy. There is no copy left after a rollback.
	backup := filepath.Join(c.temp, "old")
	old, err := c.root.OpenRoot(backup)
	if err == nil {
		defer func() { _ = old.Close() }()
		for _, path := range slices.Backward(c.checked) {
			if err := old.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
		err = c.root.Remove(backup)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return c.root.Remove(c.temp)
}

func (c *change) rollback() error {
	backup := filepath.Join(c.temp, "old")
	var err error
	if c.installed {
		err = c.root.Rename(c.leaf, filepath.Join(c.temp, "new"))
	}
	if err == nil && c.moved && c.remove {
		// Renaming a link would replace a file that appeared here since.
		if _, statErr := c.root.Lstat(c.leaf); !errors.Is(statErr, fs.ErrNotExist) {
			err = errors.New("something else is there now")
		}
	}
	if err == nil && c.moved {
		err = c.root.Rename(backup, c.leaf)
	}
	if err != nil {
		if c.moved {
			return fmt.Errorf("rollback failed for %s, backup at %s: %w", c.leaf, filepath.Join(c.root.Name(), backup), err)
		}
		return fmt.Errorf("rollback failed for %s: %w", c.leaf, err)
	}
	c.moved = false
	return nil
}
