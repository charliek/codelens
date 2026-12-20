package skill

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charliek/codelens/skills"
	"go.yaml.in/yaml/v3"
)

func TestEmbeddedSkills(t *testing.T) {
	docs, err := filepath.Glob("../../../skills/*/SKILL.md")
	if err != nil || len(docs) == 0 {
		t.Fatalf("find skill sources: %v", err)
	}
	entries, err := fs.ReadDir(skills.Bundle, ".")
	if err != nil || len(entries) != len(docs) {
		t.Fatalf("embedded %d skills, want %d: %v", len(entries), len(docs), err)
	}
	for _, doc := range docs {
		name := filepath.Base(filepath.Dir(doc))
		t.Run(name, func(t *testing.T) {
			data, err := skills.Bundle.ReadFile(name + "/SKILL.md")
			if err != nil {
				t.Fatal(err)
			}
			header, body, ok := strings.Cut(strings.TrimPrefix(string(data), "---\n"), "\n---\n")
			if !strings.HasPrefix(string(data), "---\n") || !ok || strings.TrimSpace(body) == "" {
				t.Fatal("missing frontmatter or body")
			}
			var meta struct{ Name, Description string }
			if err := yaml.Unmarshal([]byte(header), &meta); err != nil {
				t.Fatal(err)
			}
			if meta.Name != name || strings.TrimSpace(meta.Description) == "" || utf8.RuneCountInString(meta.Description) > 1024 {
				t.Errorf("invalid name %q or description length %d", meta.Name, utf8.RuneCountInString(meta.Description))
			}
		})
	}
}
