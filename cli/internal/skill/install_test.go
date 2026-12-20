package skill

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/charliek/codelens/skills"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func install(t *testing.T, opts Options) Report {
	t.Helper()
	report, err := Install(opts)
	must(t, err)
	if len(report.Skills) != 5 {
		t.Fatalf("unexpected report: %+v", report)
	}
	return report
}

func missing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %s to be absent: %v", path, err)
	}
}

func noTemps(t *testing.T, base string) {
	t.Helper()
	must(t, filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if strings.HasPrefix(filepath.Base(path), ".codelens-install-") {
			t.Errorf("leftover staging directory %s", path)
		}
		return err
	}))
}

func TestInstallAndRefresh(t *testing.T) {
	opts := Options{Base: t.TempDir(), Link: true}
	first := install(t, opts)
	for _, r := range first.Skills {
		if r.Status != "installed" || r.Scope != "user" || r.Version == "" || !sameDirectory(r.Dir, r.Link) {
			t.Fatalf("bad initial install: %+v", r)
		}
		target, err := os.Readlink(r.Link)
		must(t, err)
		if target != "../../.agents/skills/"+r.Skill || r.Target != target {
			t.Errorf("unexpected link %q", target)
		}
		for _, rel := range r.Files {
			got, err := os.ReadFile(filepath.Join(r.Dir, rel))
			must(t, err)
			want, err := skills.Bundle.ReadFile(r.Skill + "/" + rel)
			must(t, err)
			if !bytes.Equal(got, want) {
				t.Errorf("contents differ: %s", rel)
			}
		}
	}
	last := first.Skills[4]
	helper := filepath.Join(last.Dir, "scripts/endpoints.sh")
	info, err := os.Stat(helper)
	must(t, err)
	if info.Mode()&0o100 == 0 {
		t.Fatal("helper is not executable")
	}
	for _, r := range install(t, opts).Skills {
		if r.Status != "unchanged" {
			t.Fatal(r)
		}
	}
	must(t, os.Chmod(helper, 0o644))
	doc := filepath.Join(first.Skills[0].Dir, "SKILL.md")
	must(t, os.WriteFile(doc, []byte("previous version"), 0o644))
	must(t, os.RemoveAll(first.Skills[1].Dir)) // leaves a dangling managed link
	must(t, os.Remove(first.Skills[2].Link))
	for i, r := range install(t, opts).Skills {
		want := "updated"
		if i == 3 {
			want = "unchanged"
		}
		if r.Status != want || !sameDirectory(r.Dir, r.Link) {
			t.Fatal(r)
		}
	}
	for _, r := range install(t, opts).Skills {
		if r.Status != "unchanged" {
			t.Fatal(r)
		}
	}
	noTemps(t, opts.Base)
}

func TestLinkOptions(t *testing.T) {
	for _, opts := range []Options{{}, {Project: true}, {Project: true, Link: true}} {
		opts.Base = t.TempDir()
		if !opts.Link {
			must(t, os.WriteFile(filepath.Join(opts.Base, ".claude"), nil, 0o644))
		}
		for _, r := range install(t, opts).Skills {
			if (r.Link != "") != opts.Link || (r.Target != "") != opts.Link || (r.Scope == "project") != opts.Project {
				t.Fatal(r)
			}
			if opts.Link && !sameDirectory(r.Dir, r.Link) {
				t.Fatal(r)
			}
		}
	}
}

func TestUnmanagedDestinations(t *testing.T) {
	for _, dot := range []string{".agents", ".claude"} {
		for _, kind := range []string{"file", "directory", "symlink", "dangling"} {
			t.Run(dot+"/"+kind, func(t *testing.T) {
				opts := Options{Base: t.TempDir(), Link: true}
				outside := t.TempDir()
				keep := filepath.Join(outside, "keep")
				must(t, os.WriteFile(keep, nil, 0o644))
				path := filepath.Join(opts.Base, dot, "skills", "codelens-spring-web-analysis")
				must(t, os.MkdirAll(filepath.Dir(path), 0o755))
				switch kind {
				case "file":
					must(t, os.WriteFile(path, nil, 0o644))
				case "directory":
					must(t, os.Mkdir(path, 0o755))
					must(t, os.WriteFile(filepath.Join(path, "SKILL.md"), []byte("mine"), 0o644))
				case "symlink":
					must(t, os.Symlink(outside, path))
				case "dangling":
					must(t, os.Symlink("../../.agents/skills/missing/../codelens-spring-web-analysis", path))
				}
				if _, err := Install(opts); err == nil || !strings.Contains(err.Error(), "--force") {
					t.Fatal(err)
				}
				// The conflict was on the last skill. No earlier install may leak through.
				missing(t, filepath.Join(opts.Base, ".agents/skills/codelens-jvm-analysis"))
				other := ".agents"
				if dot == ".agents" {
					other = ".claude"
				}
				missing(t, filepath.Join(opts.Base, other))
				opts.Force = true
				r := install(t, opts).Skills[4]
				if r.Status != "updated" || !sameDirectory(r.Dir, r.Link) {
					t.Fatal(r)
				}
				_, err := os.Stat(keep)
				must(t, err)
				noTemps(t, opts.Base)
			})
		}
	}
}

func TestUnexpectedContents(t *testing.T) {
	for _, kind := range []string{"extra", "emptydir", "oversized", "marker", "fifo", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			opts := Options{Base: t.TempDir()}
			dir := install(t, opts).Skills[0].Dir
			doc := filepath.Join(dir, "SKILL.md")
			switch kind {
			case "extra":
				must(t, os.WriteFile(filepath.Join(dir, "notes"), nil, 0o644))
			case "emptydir":
				must(t, os.Mkdir(filepath.Join(dir, "notes"), 0o755))
			case "oversized":
				must(t, os.Truncate(doc, 2<<20))
			case "marker":
				must(t, os.WriteFile(filepath.Join(dir, marker), []byte("unrelated"), 0o644))
			case "fifo":
				must(t, os.Remove(doc))
				must(t, syscall.Mkfifo(doc, 0o600))
			case "symlink":
				must(t, os.Remove(doc))
				must(t, os.Symlink(marker, doc))
			}
			if _, err := Install(opts); err == nil {
				t.Fatal("accepted unmanaged contents")
			}
			opts.Force = true
			if r := install(t, opts).Skills[0]; r.Status != "updated" {
				t.Fatal(r)
			}
			noTemps(t, opts.Base)
		})
	}
}

func TestParents(t *testing.T) {
	for _, part := range []string{".agents", ".claude", ".agents/skills", ".claude/skills"} {
		for _, kind := range []string{"symlink", "file"} {
			t.Run(part+"/"+kind, func(t *testing.T) {
				opts := Options{Base: t.TempDir(), Project: true, Link: true, Force: true}
				path := filepath.Join(opts.Base, part)
				must(t, os.MkdirAll(filepath.Dir(path), 0o755))
				outside := t.TempDir()
				if kind == "symlink" {
					must(t, os.Symlink(outside, path))
				} else {
					must(t, os.WriteFile(path, nil, 0o644))
				}
				if _, err := Install(opts); err == nil {
					t.Fatal("accepted unsafe parent")
				}
				entries, err := os.ReadDir(outside)
				must(t, err)
				if len(entries) != 0 {
					t.Fatal(entries)
				}
			})
		}
	}
}

func TestOverlap(t *testing.T) {
	for _, nested := range []string{"", "codelens-jvm-analysis", "codelens-spring-web-analysis/subdir"} {
		t.Run(nested, func(t *testing.T) {
			opts := Options{Base: t.TempDir(), Link: true, Force: true}
			target := filepath.Join(opts.Base, ".agents/skills", nested)
			must(t, os.MkdirAll(target, 0o755))
			keep := filepath.Join(target, "keep")
			must(t, os.WriteFile(keep, nil, 0o644))
			must(t, os.Mkdir(filepath.Join(opts.Base, ".claude"), 0o755))
			must(t, os.Symlink(target, filepath.Join(opts.Base, ".claude/skills")))
			if _, err := Install(opts); err == nil || !strings.Contains(err.Error(), "overlap") {
				t.Fatal(err)
			}
			_, err := os.Stat(keep)
			must(t, err)
		})
	}
}

func TestDotfilesAndPlugin(t *testing.T) {
	opts := Options{Base: t.TempDir(), Link: true}
	dotfiles := filepath.Join(opts.Base, "dotfiles/claude")
	must(t, os.MkdirAll(dotfiles, 0o755))
	must(t, os.Symlink(dotfiles, filepath.Join(opts.Base, ".claude")))
	realSkills := filepath.Join(opts.Base, "shared/my-skills")
	must(t, os.MkdirAll(realSkills, 0o755))
	must(t, os.Mkdir(filepath.Join(opts.Base, ".agents"), 0o755))
	must(t, os.Symlink(realSkills, filepath.Join(opts.Base, ".agents/skills")))
	settings := filepath.Join(opts.Base, "settings")
	must(t, os.WriteFile(settings, []byte(`{"enabledPlugins":{"codelens@codelens":true}}`), 0o644))
	must(t, os.Symlink(settings, filepath.Join(dotfiles, "settings.json")))
	report := install(t, opts)
	if !strings.Contains(report.Note, "--no-claude") {
		t.Fatal(report)
	}
	for _, r := range report.Skills {
		if filepath.IsAbs(r.Target) || !sameDirectory(r.Link, r.Dir) {
			t.Fatal(r)
		}
	}
	must(t, os.Remove(settings))
	must(t, syscall.Mkfifo(settings, 0o600))
	if r := install(t, opts); r.Note != "" {
		t.Fatal(r)
	}
	noTemps(t, opts.Base)
}

func TestRollbackWholeSet(t *testing.T) {
	opts := Options{Base: t.TempDir(), Link: true, Force: true}
	canon, err := resolveParent(opts, ".agents")
	must(t, err)
	claude, err := resolveParent(opts, ".claude")
	must(t, err)
	for _, p := range []parent{canon, claude} {
		must(t, os.MkdirAll(p.path, 0o755))
		must(t, os.WriteFile(filepath.Join(p.path, "codelens-jvm-analysis"), []byte("original"), 0o644))
	}
	first, changes, err := plan(opts, canon, claude, "codelens-jvm-analysis")
	must(t, err)
	second, more, err := plan(opts, canon, claude, "codelens-source-lookup")
	must(t, err)
	more[1].target = "wrong" // force verification failure after all four renames
	if err := apply(opts, append(changes, more...), []Result{first, second}); err == nil || !strings.Contains(err.Error(), "verify") {
		t.Fatal(err)
	}
	for _, path := range []string{first.Dir, first.Link} {
		data, err := os.ReadFile(path)
		must(t, err)
		if string(data) != "original" {
			t.Fatal(path)
		}
	}
	missing(t, second.Dir)
	missing(t, second.Link)
	noTemps(t, opts.Base)
}

func TestFileAddedAfterPreflight(t *testing.T) {
	opts := Options{Base: t.TempDir(), Link: true}
	r := install(t, opts).Skills[0]
	doc := filepath.Join(r.Dir, "SKILL.md")
	must(t, os.WriteFile(doc, []byte("old version"), 0o644))
	canonical, err := resolveParent(opts, ".agents")
	must(t, err)
	claude, err := resolveParent(opts, ".claude")
	must(t, err)
	result, changes, err := plan(opts, canonical, claude, r.Skill)
	must(t, err)

	// A writer can add a file without changing the directory's identity.
	notes := filepath.Join(r.Dir, "notes.md")
	must(t, os.WriteFile(notes, []byte("keep me"), 0o644))
	if err := apply(opts, changes, []Result{result}); err == nil {
		t.Fatal("replaced directory with unexpected files")
	}
	for path, want := range map[string]string{doc: "old version", notes: "keep me"} {
		got, err := os.ReadFile(path)
		must(t, err)
		if string(got) != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	if !sameDirectory(r.Dir, r.Link) {
		t.Fatal("lost Claude link")
	}
	noTemps(t, opts.Base)
}
