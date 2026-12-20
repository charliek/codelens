// Package skills makes the repository's installable skill directories available
// to the CLI module without generating a second discoverable SKILL.md tree.
package skills

import "embed"

// Bundle contains only published skills, excluding local evaluation workspaces.
//
//go:embed codelens-jvm-analysis codelens-kotlin-linting codelens-ratpack-analysis
//go:embed codelens-source-lookup codelens-spring-web-analysis
var Bundle embed.FS
