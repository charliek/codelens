package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise actual process exits and stdout independently of the JVM fixtures.
func TestSkillCLI(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "codelens")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := t.TempDir()
	// The child has no PWD, so Getwd resolves aliases such as /var on macOS.
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(code int, args ...string) string {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir = project
		cmd.Env = []string{"HOME=" + home}
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != code || stderr.Len() != 0 {
			t.Fatalf("%v: want exit %d, got %v, stdout=%s stderr=%s", args, code, err, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	if help := run(0, "skill"); !strings.Contains(help, "install") {
		t.Fatal(help)
	}
	for _, args := range [][]string{
		{"skill", "secret-token", "--json"},
		{"skill", "install", "secret-token", "--json"},
		{"skill", "install", "--claude", "--no-claude", "--json"},
		{"skill", "install", "--project", "secret-token", "--json"},
		{"skill", "install", "--json", "--table"},
		{"skill", "status", "secret-token", "--json"},
		{"skill", "uninstall", "secret-token", "--json"},
	} {
		out := run(2, args...)
		var failure map[string]string
		if json.Unmarshal([]byte(out), &failure) != nil || failure["error"] == "" || strings.Contains(out, "secret-token") {
			t.Errorf("bad usage error: %s", out)
		}
	}
	for _, tc := range []struct {
		flags         []string
		scope, status string
		link          bool
	}{
		{[]string{"--json"}, "user", "installed", true},
		{nil, "user", "unchanged", true},
		{[]string{"--no-claude"}, "user", "unchanged", false},
		{[]string{"--project"}, "project", "installed", false},
		{[]string{"--project", "--claude"}, "project", "updated", true},
	} {
		out := run(0, append([]string{"skill", "install"}, tc.flags...)...)
		var report struct{ Skills []map[string]any }
		if err := json.Unmarshal([]byte(out), &report); err != nil || len(report.Skills) != 5 {
			t.Fatalf("bad JSON: %s", out)
		}
		base := home
		if tc.scope == "project" {
			base = project
		}
		for _, r := range report.Skills {
			name, _ := r["skill"].(string)
			files, _ := r["files"].([]any)
			_, link := r["link"]
			_, target := r["target"]
			if name == "" || len(files) == 0 || r["version"] == nil || r["scope"] != tc.scope || r["status"] != tc.status ||
				link != tc.link || target != tc.link || r["dir"] != filepath.Join(base, ".agents", "skills", name) {
				t.Fatal(r)
			}
		}
	}
	path := filepath.Join(home, ".agents/skills/codelens-jvm-analysis/mine")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var failure map[string]string
	out := run(1, "skill", "install", "--json")
	if json.Unmarshal([]byte(out), &failure) != nil || !strings.Contains(failure["error"], "--force") {
		t.Fatal(out)
	}
	if table := run(0, "skill", "install", "--force", "--table"); !strings.Contains(table, "updated") || strings.HasPrefix(table, "{") {
		t.Fatal(table)
	}
	type entry struct {
		State, Status, Link string
		Edited, Outdated    *bool
	}
	skills := func(args ...string) []entry {
		t.Helper()
		var report struct {
			CLI    string
			Skills []entry
		}
		out := run(0, append([]string{"skill"}, args...)...)
		if err := json.Unmarshal([]byte(out), &report); err != nil || report.CLI != "codelens" || len(report.Skills) != 5 {
			t.Fatalf("bad JSON: %s", out)
		}
		return report.Skills
	}
	for _, e := range skills("status", "--json") {
		if e.State != "managed" || e.Link == "" || e.Edited == nil || *e.Edited || e.Outdated == nil || *e.Outdated {
			t.Errorf("bad status: %+v", e)
		}
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "SKILL.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if table := run(0, "skill", "status", "--table"); !strings.Contains(table, "edited") {
		t.Fatal(table)
	}
	out = run(1, "skill", "uninstall", "--json")
	if json.Unmarshal([]byte(out), &failure) != nil || !strings.Contains(failure["error"], "--force") {
		t.Fatal(out)
	}
	for _, e := range skills("uninstall", "--force", "--json") {
		if e.Status != "removed" || e.Link == "" {
			t.Errorf("bad removal: %+v", e)
		}
	}
	for _, e := range skills("status", "--json") {
		if e.State != "missing" || e.Edited != nil {
			t.Errorf("bad status: %+v", e)
		}
	}
	for _, e := range skills("status", "--project", "--json") {
		if e.State != "managed" {
			t.Errorf("bad project status: %+v", e)
		}
	}
	if out := run(0, "--version"); out != run(0, "version") {
		t.Errorf("--version says %q", out)
	}
}
