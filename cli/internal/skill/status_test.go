package skill

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const oldMarker = "managed by codelens skill install (0.1.2)\n"

func status(t *testing.T, base string, project bool) Installed {
	t.Helper()
	r, err := Status(base, project)
	must(t, err)
	if len(r.Skills) != 5 {
		t.Fatalf("unexpected status: %+v", r)
	}
	return r
}

// check compares one skill with its expected state: managed copies as
// "edited outdated", with ? for an unknown edited.
func check(t *testing.T, base string, i int, want string) Entry {
	t.Helper()
	e := status(t, base, false).Skills[i]
	got := e.State
	if e.Copy != nil {
		words := []string{}
		if e.Edited == nil {
			words = append(words, "edited?")
		} else if *e.Edited {
			words = append(words, "edited")
		}
		if e.Outdated {
			words = append(words, "outdated")
		}
		got = strings.Join(words, " ")
	}
	if got != want {
		t.Helper()
		t.Errorf("%s is %q, want %q", e.Skill, got, want)
	}
	return e
}

// The vector in the shared convention, so every CLI computes the same one.
func TestFingerprintVector(t *testing.T) {
	dir := t.TempDir()
	must(t, os.Mkdir(filepath.Join(dir, "references"), 0o755))
	for name, text := range map[string]string{
		"SKILL.md": "hello\n", "references/a.md": "world\n", "references/.DS_Store": "", marker: oldMarker,
	} {
		must(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
	}
	got, _, err := readTree(dir)
	must(t, err)
	if want := "fbd45a481ea0fd73ae4a10f6ad7ecec299c21f96c1cd2a0f27bdb5cf9bfaa297"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	must(t, os.Symlink("SKILL.md", filepath.Join(dir, "link")))
	if got, _, err = readTree(dir); got != "" || err != nil {
		t.Errorf("a symlink was accepted: %q, %v", got, err)
	}
}

func TestStatus(t *testing.T) {
	home := t.TempDir()
	check(t, home, 0, stateMissing)
	missing(t, filepath.Join(home, ".agents"))
	first := install(t, Options{Base: home, Link: true})
	r := status(t, home, false)
	for i, e := range r.Skills {
		check(t, home, i, "")
		if e.Dir != first.Skills[i].Dir || e.Link != first.Skills[i].Link || e.Version != first.Skills[i].Version {
			t.Errorf("bad entry: %+v", e)
		}
	}
	if got := strings.Join(r.Update, " "); got != "codelens skill install" {
		t.Error(got)
	}

	// Each skill is judged on its own.
	dir := first.Skills[1].Dir
	doc, mark := filepath.Join(dir, "SKILL.md"), filepath.Join(dir, marker)
	original, err := os.ReadFile(doc)
	must(t, err)
	must(t, os.WriteFile(doc, []byte("mine"), 0o644))
	check(t, home, 1, "edited")
	check(t, home, 0, "")
	must(t, os.Remove(doc))
	check(t, home, 1, "edited")
	must(t, os.WriteFile(doc, original, 0o644))
	extra := filepath.Join(dir, "mine")
	must(t, os.WriteFile(extra, nil, 0o644))
	check(t, home, 1, "edited")
	must(t, os.Remove(extra))

	// An earlier version's files, as that version wrote them.
	must(t, os.WriteFile(doc, []byte("earlier"), 0o644))
	sum, _, err := readTree(dir)
	must(t, err)
	must(t, os.WriteFile(mark, []byte(oldMarker+fingerprintLine(sum)), 0o644))
	if e := check(t, home, 1, "outdated"); e.Version != "0.1.2" {
		t.Error(e.Version)
	}
	// Markers from before the fingerprint.
	must(t, os.WriteFile(mark, []byte(oldMarker), 0o644))
	out, err := json.Marshal(check(t, home, 1, "edited? outdated"))
	must(t, err)
	if !strings.Contains(string(out), `"edited":null`) {
		t.Error(string(out))
	}
	must(t, os.WriteFile(doc, original, 0o644))
	check(t, home, 1, "")
	must(t, os.Remove(mark))
	out, err = json.Marshal(check(t, home, 1, stateUnmanaged))
	must(t, err)
	if strings.Contains(string(out), "edited") {
		t.Error(string(out))
	}
}

// Updating keeps the links as they are.
func TestStatusUpdateCommand(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want string
	}{
		{Options{}, "--no-claude"},
		{Options{Link: true}, ""},
		{Options{Project: true}, "--project"},
		{Options{Project: true, Link: true}, "--project --claude"},
	} {
		tc.opts.Base = t.TempDir()
		install(t, tc.opts)
		r := status(t, tc.opts.Base, tc.opts.Project)
		if got := strings.Join(r.Update[3:], " "); got != tc.want {
			t.Errorf("%+v: %q", tc.opts, got)
		}
		if slices.Contains(r.Remove, "--project") != tc.opts.Project {
			t.Error(r.Remove)
		}
	}
}

func TestUninstall(t *testing.T) {
	home := t.TempDir()
	opts := Options{Base: home}
	remove := func(t *testing.T, force bool, want string) Removal {
		t.Helper()
		r, err := Uninstall(Options{Base: home, Force: force})
		must(t, err)
		for _, gone := range r.Skills {
			if gone.Status != want {
				t.Errorf("%+v, want %s", gone, want)
			}
			missing(t, gone.Dir)
		}
		noTemps(t, home)
		return r
	}
	remove(t, false, "absent")
	missing(t, filepath.Join(home, ".agents"))

	linked := Options{Base: home, Link: true}
	first := install(t, linked)
	for i, gone := range remove(t, false, "removed").Skills {
		if gone.Link != first.Skills[i].Link {
			t.Errorf("link not removed: %+v", gone)
		}
		missing(t, first.Skills[i].Link)
	}

	// Links to where the copies were are still CodeLens's. One that leads
	// elsewhere isn't.
	install(t, linked)
	for _, s := range first.Skills {
		must(t, os.RemoveAll(s.Dir))
	}
	remove(t, false, "removed")
	install(t, opts)
	foreign := first.Skills[2].Link
	must(t, os.Symlink(home, foreign))
	if gone := remove(t, false, "removed").Skills[2]; gone.Link != "" {
		t.Errorf("removed a foreign link: %+v", gone)
	}
	if target, err := os.Readlink(foreign); err != nil || target != home {
		t.Errorf("foreign link changed: %s, %v", target, err)
	}
	must(t, os.Remove(foreign))

	// One edited skill keeps them all.
	install(t, linked)
	last := first.Skills[4]
	must(t, os.WriteFile(filepath.Join(last.Dir, "SKILL.md"), []byte("mine"), 0o644))
	if _, err := Uninstall(opts); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatal(err)
	}
	for _, s := range first.Skills {
		if !sameDirectory(s.Dir, s.Link) {
			t.Errorf("%s was removed", s.Skill)
		}
	}
	noTemps(t, home)
	remove(t, true, "removed")

	// With --force, a file that can't be read is no reason to keep the copy.
	install(t, linked)
	must(t, os.WriteFile(filepath.Join(last.Dir, "locked"), nil, 0))
	if _, err := Uninstall(opts); err == nil {
		t.Fatal("removed a copy with a file that isn't CodeLens's")
	}
	remove(t, true, "removed")

	// What CodeLens didn't write stays, whatever the flags.
	install(t, linked)
	must(t, os.Remove(filepath.Join(last.Dir, marker)))
	for _, force := range []bool{false, true} {
		if _, err := Uninstall(Options{Base: home, Force: force}); err == nil || !strings.Contains(err.Error(), "not written by codelens") {
			t.Fatal(err)
		}
	}
	check(t, home, 0, "")
	check(t, home, 4, stateUnmanaged)
	noTemps(t, home)
}

// Without links, install never looks at .claude. Neither may these fail on it.
func TestUnusableClaudeLayout(t *testing.T) {
	base, outside := t.TempDir(), t.TempDir()
	theirs := filepath.Join(outside, "skills", "codelens-jvm-analysis")
	must(t, os.MkdirAll(filepath.Dir(theirs), 0o755))
	must(t, os.Symlink(filepath.Join(base, ".agents/skills/codelens-jvm-analysis"), theirs))
	must(t, os.Symlink(outside, filepath.Join(base, ".claude")))
	opts := Options{Base: base, Project: true}
	first := install(t, opts)
	for _, e := range status(t, base, true).Skills {
		if e.State != stateManaged || e.Link != "" {
			t.Errorf("bad entry: %+v", e)
		}
	}
	_, err := Uninstall(opts)
	must(t, err)
	missing(t, first.Skills[0].Dir)
	if _, err := os.Lstat(theirs); err != nil {
		t.Errorf("removed a link outside the project: %v", err)
	}
}

func TestUninstallRollback(t *testing.T) {
	home := t.TempDir()
	opts := Options{Base: home, Link: true}
	first := install(t, opts)
	all, err := places(home, false)
	must(t, err)
	var changes []*change
	for _, p := range all {
		p.dir.remove, p.link.remove = true, true
		changes = append(changes, p.dir, p.link)
	}
	// The last one was replaced after it was looked at.
	last := first.Skills[4].Link
	must(t, os.Remove(last))
	must(t, os.WriteFile(last, []byte("other"), 0o644))
	if err := apply(opts, changes, nil); err == nil {
		t.Fatal("want an error")
	}
	for _, s := range first.Skills[:4] {
		if !sameDirectory(s.Dir, s.Link) {
			t.Errorf("%s was not put back", s.Skill)
		}
	}
	check(t, home, 4, "")
	noTemps(t, home)
}

// A program with a folder open can add a file after the last look at it.
func TestUninstallKeepsWhatCameLate(t *testing.T) {
	for _, late := range []bool{false, true} {
		home := t.TempDir()
		opts := Options{Base: home}
		first := install(t, opts)
		// Neither counts as an edit, so both go with the copy.
		must(t, os.WriteFile(filepath.Join(first.Skills[0].Dir, ".DS_Store"), nil, 0o644))
		must(t, os.Mkdir(filepath.Join(first.Skills[0].Dir, "empty"), 0o755))
		all, err := places(home, false)
		must(t, err)
		c := all[0].dir
		c.remove, c.temp = true, ".codelens-install-test"
		c.root, err = openParent(opts, c.parent)
		must(t, err)
		must(t, c.root.Mkdir(c.temp, 0o700))
		must(t, commit([]*change{c}, nil, false))
		notes := filepath.Join(c.root.Name(), c.temp, "old", "notes")
		if late {
			must(t, os.WriteFile(notes, []byte("keep"), 0o644))
		}
		if err := c.cleanUp(); (err != nil) != late {
			t.Errorf("late=%v: %v", late, err)
		}
		if late {
			if text, err := os.ReadFile(notes); err != nil || string(text) != "keep" {
				t.Errorf("the late file = %q, %v", text, err)
			}
		} else {
			noTemps(t, home)
		}
		must(t, c.root.Close())
	}
}
