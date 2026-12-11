package settings

import (
	"os"
	"path/filepath"
)

// FindServerJAR returns the path to the codelens-server-all.jar following
// the priority order locked in the plan:
//
//  1. --server-jar flag (caller passes via overrideFromFlag)
//  2. CODELENS_SERVER_JAR env var (already loaded into Settings.ServerJAROverride)
//  3. $CODELENS_REPO_PATH/server/app/build/libs/codelens-server-all.jar
//  4. walked-up repo root JAR (presence of gradlew + settings.gradle.kts)
//  5. ../libexec/codelens-server-all.jar relative to the binary (Homebrew,
//     .deb), then ../lib/codelens/codelens-server-all.jar (Arch package)
//  6. ~/.codelens/codelens-server-all.jar (installed convention)
//
// Returns "" if none of the candidates point at an existing file.
func FindServerJAR(s *Settings, overrideFromFlag string) string {
	candidates := []string{}

	if overrideFromFlag != "" {
		candidates = append(candidates, overrideFromFlag)
	}
	if s != nil && s.ServerJAROverride != "" {
		candidates = append(candidates, s.ServerJAROverride)
	}
	if s != nil && s.RepoPath != "" {
		candidates = append(candidates, filepath.Join(s.RepoPath, "server", "app", "build", "libs", "codelens-server-all.jar"))
	}
	if repo, err := FindRepoPath(s); err == nil {
		candidates = append(candidates, filepath.Join(repo, "server", "app", "build", "libs", "codelens-server-all.jar"))
	}
	candidates = append(candidates, installedJARPaths()...)
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".codelens", "codelens-server-all.jar"))
	}

	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}
	return ""
}

// installedJARPaths returns the JAR locations for a packaged install, relative
// to the resolved codelens binary. Homebrew symlinks bin/codelens into the
// Cellar, so we resolve symlinks first. Returns nil if the executable can't be
// resolved.
func installedJARPaths() []string {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return packagedJARs(exe)
}

// packagedJARs maps a resolved binary path to the JAR locations packages use,
// in order: <prefix>/libexec (Homebrew, .deb, manual layout) and
// <prefix>/lib/codelens (Arch, whose packaging guidelines keep a package's
// private files under /usr/lib/<pkg>). Split out for testability.
func packagedJARs(exePath string) []string {
	prefix := filepath.Dir(filepath.Dir(exePath))
	return []string{
		filepath.Join(prefix, "libexec", "codelens-server-all.jar"),
		filepath.Join(prefix, "lib", "codelens", "codelens-server-all.jar"),
	}
}
