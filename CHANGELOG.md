# Changelog

## v0.1.3

Added:
- **`codelens skill status`** (#72) — says for each of the five installed
  skills whether it is missing, managed or someone else's, whether it was
  edited since CodeLens wrote it, and whether it is behind this build.
  `--json` adds the commands that update and remove them. Supports `--project`
  and `--table`.
- **`codelens skill uninstall`** (#72, #74) — removes all five skills and their
  Claude Code links, or none of them. An edited copy needs `--force`, which also
  removes one with files it can't read; a copy CodeLens didn't write always
  stays. Without `--force` it deletes only what it checked, so a file added
  meanwhile is kept.
- **`codelens --version`** (#72) — prints what `codelens version` does; it used
  to be an error.

Changed:
- The `.codelens-managed` marker gains a last line, a SHA-256 over the skill's
  files (#72). `codelens skill install` adds it to copies from v0.1.2, which
  then read as updated.

## v0.1.2

*(v0.1.1 was never published — it stopped at `ci-gate` after a `version.txt`
change invalidated Gradle's test cache and exposed a stale Gradle 8.14 pin in
`GradleProjectResolverConfigCacheTest`; fixed in #66.)*

Added:
- **Bundled agent skills & `codelens skill install`** (#65) — embeds all five
  repository skills (`codelens-jvm-analysis`, `codelens-kotlin-linting`,
  `codelens-ratpack-analysis`, `codelens-source-lookup`,
  `codelens-spring-web-analysis`) directly from `skills/` and installs or
  refreshes them under `~/.agents/skills/<name>/` (`.codelens-managed` marker)
  with per-skill relative symlinks at `~/.claude/skills/<name>`. Supports
  `--no-claude`, `--project`, `--claude`, `--force`, `--json` (multi-skill
  `{"skills": [...]}` envelope), and `--table`, with four-phase preflight,
  `os.OpenRoot` project confinement, post-move TOCTOU recheck, whole-set
  rollback, and Claude plugin overlap advisory.

Maintenance:
- Pinned `GradleProjectResolverConfigCacheTest` to Gradle `9.9.4` (matching
  the repository wrapper) for JDK 25 compatibility (#66).
- Updated release-flow and skill installation docs (#63, #65), dropped the
  Codecov CI upload (#64), and refreshed GitHub Actions and Zensical deps
  (#61, #62).

## v0.1.0

Breaking:
- **The server now requires JDK 25 or newer** (it was 21; #60). The server JAR is
  Java 25 bytecode, the CLI's server-JDK search range is now 25–27 (was
  21–25), and the Homebrew caveats / deb description name JDK 25. Target
  projects are unaffected: they can still build with any JDK they declare.
  Driven by ClassGraph 6, which requires JDK 25.
- `classes show` lists a class's fields, methods and annotations in name order
  (ClassGraph 6 sorts declared members). The JSON shape is unchanged; only the
  array order differs, so consumers that matched by position should match by
  name.

Distribution:
- **Arch Linux / Omarchy package.** Releases now also build
  `codelens-<version>-1-<x86_64|aarch64>.pkg.tar.zst`, published to the
  stridelabs pacman repo (`pkgs.stridelabs.ai`) by apt-charliek: install with
  `omarchy pkg add codelens` or `pacman -S codelens`. It installs
  `/usr/bin/codelens` and `/usr/lib/codelens/codelens-server-all.jar`, which
  the CLI now also checks. Like the `.deb` it has no hard JDK dependency (a
  mise/SDKMAN JDK is the usual source); `jre25-openjdk-headless` is listed as
  optional. Verified by installing in an `archlinux` container with a mise
  JDK, Arch's JDK 25, and its JDK 27.
- The `.deb` and Arch packages pin the server JAR to mode `0644`; it inherited
  the build file's mode, so a build under a `077` umask shipped a JAR only
  root could read.
- With no JDK to run the server, `codelens start` says what to install instead
  of failing with exec's `"java": executable file not found`. The "no JDKs
  found" message names the directory searched on this OS (`/usr/lib/jvm` on
  Linux) instead of always the macOS one.

Fixes:
- Decompiling library classes with no source JAR always failed with "No output
  produced" (CFR's `jarfilter` was given a path instead of a class-name regex,
  and the output sink rejected the type CFR sent). It now works, including for
  inner classes.
- Library source lookup finds Kotlin Multiplatform sources under
  `jvmMain/`/`commonMain/` and prefers the JVM `actual` over the `expect`; it
  uses the class's bytecode `SourceFile` attribute to find files not named
  after the class, and handles source JARs without package directories.
- Project source lookup for Kotlin file facades (`ApplicationKt` →
  `Application.kt`) and classes that share a file now resolves, also via
  `SourceFile`; previously these returned `FILE_NOT_FOUND`.
- `POST /api/v1/ktlint/lint/project` and `/format/project` accept an empty
  JSON body, as their optional request intends; it returned 500 before.
- The server JAR declares `Enable-Native-Access`, silencing the JDK 24+
  restricted-method warning from the Gradle Tooling API, and logs the Java
  version it runs on at startup.

Dependencies:
- Security: cleared the Netty and logback advisories (1 critical, 15 high) that
  Ktor 3.0.2 shipped with, first by pinning Netty 4.1.142 and logback 1.5.38
  (#59), then by the Ktor upgrade below, which brings patched Netty itself.
- Kotlin 2.5.0, Ktor 3.6.2 (Netty 4.2.20 — the separate Netty pin is gone),
  kotlinx-serialization 1.13.0, logback 1.6.8, ClassGraph 6.0.3, ASM 9.11.1
  (reads class-file version 69), okhttp 5.5.1, Gradle Tooling API 9.9.4,
  ktlint 1.8.0 (one new `then-spacing` rule), JUnit 6.1.3, MockK 1.14.13.
- Build: Gradle 9.9.4, Kover 0.9.11 with freemarker constrained to 2.3.35
  (GHSA-27j2-h3m2-8237), ktlint-gradle 15.0.1. The shadow JAR now fails on
  duplicate entries instead of silently keeping one, and merges service files
  completely.
- CLI: Go 1.27, cobra 1.10.2, golangci-lint 2.16.0.
- Toolchain pinned in `.mise.toml` (Corretto 25, Go, golangci-lint, Python
  3.13 for docs), matching CI. Added `.github/dependabot.yml` (weekly, grouped
  minor/patch updates for Gradle, Go, uv and GitHub Actions).

Testing:
- New `sample-modern-jvm-app` fixture and `TestE2EModern` golden suite: Java 25
  language features (records, sealed types, pattern switches, flexible
  constructor bodies, module imports, scoped values, virtual threads) compiled
  to class-file version 69, mixed with Kotlin facades and multi-class files.
  The test checks the fixture really is version 69.
- The e2e suite now fails, instead of silently skipping, when a fixture doesn't
  compile. Fixtures apply the Foojay toolchain resolver and pin their JDK, so
  goldens no longer depend on which JDK happens to run Gradle.

Release process:
- The release workflow's new `ci-gate` job blocks publishing until the
  `ci-success` aggregate check is green on the tagged commit, and `ci-success`
  now includes the package snapshot validation, so a broken `.deb` (or Arch)
  config can't ship. `main`'s ruleset requires `ci-success`. GoReleaser is
  pinned to `~> v2` (#55).

Documentation:
- Migrated the docs site from Material for MkDocs to
  [Zensical](https://zensical.org), the successor from the same team (Material
  entered maintenance mode in November 2025 and now warns on every build that
  MkDocs 2.0 will remove the plugin and theming systems with no migration
  path). `mkdocs.yml` is replaced by a native `zensical.toml`; docs content is
  unchanged.

  The look now comes from the shared
  [stridelabs-docs-theme](https://github.com/charliek/stridelabs-docs-theme)
  package rather than per-repo config, so restyling the fleet is a version bump
  instead of an edit in every repo. Fonts are self-hosted by the theme — the
  site no longer requests anything from `fonts.googleapis.com` or
  `fonts.gstatic.com`.

  Verified against the pre-migration build: identical 12-page set and all 153
  heading anchors preserved across the 11 content pages, so existing deep links
  still resolve. Page `<title>` now derives from the page `<h1>` rather than the
  nav label, which is the one intentional difference.

- Added a `Docs PR Build` workflow. Docs previously built only on push to
  `main`, and without `--strict` — a broken link or anchor could land on `main`
  and was caught at deploy time or not at all. Both workflows now build
  `--strict` and watch `uv.lock`.

- **Fixed the docs header lockup overlapping the site title in the mobile
  drawer.** Behind the hamburger menu on a phone, the divider and project icon
  painted on top of the site name. Zensical sizes that drawer slot for a single
  glyph, so the wider lockup overflowed it. Fixed upstream in
  [stridelabs-docs-theme](https://github.com/charliek/stridelabs-docs-theme)
  v0.2.2; this bumps the pin. Desktop was never affected.

## v0.0.7

Distribution:
- Linux `.deb` packaging. codelens now publishes
  `codelens_<version>_<arch>.deb` for `amd64` and `arm64`, installable on
  Ubuntu/Pop!_OS 24.04+ via the apt-charliek repo (`sudo apt install codelens`)
  alongside the existing Homebrew path. The deb places the CLI at
  `/usr/local/bin/codelens` and the server JAR at
  `/usr/local/libexec/codelens-server-all.jar` — the libexec layout the CLI's
  JAR discovery already expects, matching Homebrew. No hard `Depends` on a JDK;
  the user supplies JDK 21+ (auto-discovered from `/usr/lib/jvm`, SDKMAN, mise,
  or Linuxbrew), as on macOS (#53).

Release process:
- Adopted the cc-plugins `release-workflows` release gate: a `ci-success`
  aggregate check (named exactly `ci-success` so the convention's
  `?check_name=ci-success` query matches) that `/release-workflows:release` and
  the release workflow poll before publishing, plus a `release-snapshot` CI job
  validating the deb artifacts on every PR. The release workflow now dispatches
  `charliek/apt-charliek` to republish apt metadata after each release (#53, #54).

## v0.0.6

Features:
- New `codelens-spring-web-analysis` skill (the Spring sibling of
  `codelens-ratpack-analysis`): endpoint inventory, request tracing,
  reactive-vs-blocking classification, `@Transactional` boundaries,
  security posture, exception handling, config binding, and DTO↔entity
  mapping — all composed from the existing framework-agnostic primitives.
  The `sample-spring-boot-app` fixture gained WebFlux routing,
  blocking-in-reactive handlers, `@RestControllerAdvice`,
  `@Transactional` self-invocation, Spring Security, MapStruct, and
  `@Valid`, with 10 new golden e2e cases (#46).
- Typed annotation attribute values. `AnnotationInfo.parameters` is now a
  typed `Map<String, AnnotationValue>` with an `AnnotationValueKind`
  discriminator (`STRING`/`BOOLEAN`/…/`CLASS`/`ENUM`/`ANNOTATION`/`ARRAY`)
  instead of a stringified map: arrays are real arrays, class literals
  carry the dotted FQN with no `.class`, enums carry `{value, enumType}`,
  and nested annotations recurse; sparse JSON omits absent fields. A route
  path is now `.parameters.value.items[0].value`, no bracket parsing
  (#41, #49). **Breaking wire-contract change** — all goldens regenerated.
- `calls --in-methods-returning <fqn>` / `--in-methods-annotated <fqn>`:
  keep only call-sites whose enclosing method returns a given type and/or
  carries a given (meta-expanded) annotation, ANDed when both are set and
  composable with `--method`. Adds `MethodInfo.descriptor` so overloads
  disambiguate. Makes blocking-in-reactive a one-query view (#44, #49).
- `annotations usages` is now scope-aware (`class`/`method`/`field`/`param`/`all`,
  default `all`) and returns the matched annotation's typed attribute
  values inline — every `@GetMapping` path, `@ExceptionHandler` type,
  `@PreAuthorize` expression, `@Value` key — as a unified, paginated,
  target-discriminated response (replaces the old class-only shape). Adds
  a shared overflow-safe pagination helper across the classes/methods/
  xref/annotations routes (#43).

Docs:
- Tag every bare code fence in `docs/reference/api.md` and `cli.md` with a
  language (markdownlint MD040) so the reference examples render with
  proper highlighting (#52).

Release process:
- CI: bump `actions/create-github-app-token` v2 → v3 (Node 24) and switch
  the release-bot token mint from the deprecated `app-id` to `client-id`
  (#48, #50).

## v0.0.5

Features:
- Cobra command groups in `codelens --help`: subcommands now render under
  three category headings (Server lifecycle, Code analysis, Kotlin tooling)
  instead of a flat list. `docs/reference/cli.md` updated to match (#40).

Release process:
- Adopt the `cc-plugins:release-workflows` convention. `scripts/release/update-version.sh`
  bumps both `version.txt` and `.claude-plugin/plugin.json` locally before the tag,
  with grep/jq-verify so silent set-version.sh no-ops fail loudly. `RELEASING.md`
  documents the per-repo policy + break-glass recovery. New
  `sanity-check-app.yml` verifies the release-bot App can reach the
  homebrew-tap before any release tries to push to it. (#47)
- Retire `HOMEBREW_TAP_TOKEN` PAT. GoReleaser's brews step now uses a
  release-bot App token minted at workflow time (scoped to
  `charliek/homebrew-tap` via `actions/create-github-app-token`'s
  `owner` + `repositories` inputs, with `permission-contents: write`
  defense-in-depth). Same App identity as roost, strix, and prox. The
  legacy secret has been deleted from the secret store.
- Server-side `Verify version files match tag` step in `release.yaml`
  catches any drift between the tagged commit's `version.txt` /
  `plugin.json` and the tag, before artifacts ship. Replaces the
  deleted `sync-version` job's contract.
- Branch protection ruleset on `main` now lists the release-bot App
  and admin role in `bypass_actors`.

## v0.0.4

Features:
- TTY-aware human/JSON dual output: commands render a human-readable table on a
  TTY and JSON when piped (or with `--json`); `--table` forces a table (#32).
- Warn when a project scans to 0 classes, signaling an uncompiled project so the
  fix (compile first) is obvious instead of an empty result (#36).

Fixes:
- Make the Gradle classpath init script compatible with Gradle's configuration
  cache (8.14+/9.x). It collected the classpath at task-execution time via
  `Task.project`, which the configuration cache forbids; resolution now reads all
  project state at configuration time so it no longer fails when the cache is
  enabled (#33).
- Broaden JDK resolution: handle SDKMAN vendor-alias forms (e.g. `21-tem`),
  discover JDKs under `/Library/Java/JavaVirtualMachines`, and give clearer
  errors when a project's declared JDK can't be resolved (#35).

Docs:
- Document installing the skills on the documentation site (#31).

## v0.0.3

- **Generalized from a Ratpack-specific tool to a general JVM facts engine.**
  The Ratpack-specific server endpoints, detectors, models, and CLI command
  groups (`handlers`, `promises`, `migration`, `modules`, `integrations`,
  `antipatterns`, `routes`) have been removed and replaced by framework-agnostic
  primitives:
  - **`calls <fqn> [--method]`** — forward call-site extraction: the invocations
    a method makes, with constant arguments and line numbers, from bytecode.
  - **`xref <typeFqn>`** — inverse type cross-reference: everything that
    references a type (extends/implements/field/param/return/annotation/
    instantiation/call-receiver), with server-side narrowing and aggregates.
  - **`deps`** — the project-wide dependency graph (JSON/DOT) and `deps
    foundation` (most depended-on classes), promoted out of the old
    `/api/v1/ratpack/dependencies*` namespace.
- **Breaking wire-contract change:** all `/api/v1/ratpack/*` endpoints are gone;
  the dependency-graph endpoints moved to `/api/v1/graph` and
  `/api/v1/graph/foundation`. `ProjectInfo.handlerCount` was removed.
- Framework-specific analysis (e.g. a Ratpack migration assessment) now lives in
  Claude Code skills as recipes over the general primitives, not in the binary.
- Test fixtures expanded to three frameworks — `sample-ratpack-app`,
  `sample-spring-boot-app`, and `sample-micronaut-app` — each scanned by the
  golden e2e suite to prove the primitives generalize.
- **`calls` now resolves lambda and method-reference targets.** Invocations made
  via `invokedynamic` (a `LambdaMetafactory` bootstrap) are captured as call sites
  flagged `invokeDynamic`, with `implMethodOwner`/`implMethodName` pointing at the
  implementation — a synthetic `lambda$…` body for a lambda, or the referenced
  method for a method reference — so inline handlers and lambda bodies are no longer
  invisible. `StringConcatFactory` (string concatenation) invokedynamics are
  recognized and skipped.
- **`xref` and `deps` now count generic type arguments.** Field, parameter, return,
  and supertype types are read from the generic signature, so a type that appears
  only as a type argument (`List<Foo>`, `Mono<Foo>`, `Repository<Foo, Id>`,
  `extends Base<Foo>`) is counted as a reference to that argument, not just its
  container, and `classes show` renders types in generic form.
- Claude Code skill triggering descriptions optimized, and the JVM- and
  Ratpack-analysis skills behavior-tested against the fixtures (the Ratpack
  inline-lambda route recipe was tightened to follow nested sub-chains).

## v0.0.2

- The target project's JDK must now be **declared**; codelens resolves it and
  passes it to the project's Gradle daemon, decoupled from the (possibly newer)
  server JVM. A missing or unresolvable declaration is a clear error instead of a
  cryptic Gradle failure. Fixes classpath resolution breaking when a newer JDK
  (e.g. 25) is installed and the target uses an older Gradle (e.g. 8.6).
- Project JDK declaration sources now include **mise** (`.mise.toml`,
  `mise.toml`, `.tool-versions`) alongside `.sdkmanrc`, `.java-version`, and
  `gradle.properties`; versions resolve via SDKMAN → Homebrew → mise. mise is
  also consulted when selecting the server JVM.
- `--project-java` remains the explicit override.

## v0.0.1

Initial public release.

- JVM codebase analysis (Java & Kotlin) via a Go CLI and a background
  Kotlin/Ktor server: classes, methods, annotations, type hierarchies,
  dependencies, and source (project, library, and JDK).
- Distributed via Homebrew (`brew tap charliek/tap && brew install codelens`),
  with the server JAR bundled alongside the binary.
- Server JDK auto-discovery across SDKMAN and Homebrew (newest installed JDK in
  21–25); target-project JDK auto-discovery for older-Gradle projects.
- Ratpack-migration helpers (handlers, promises, complexity, routes) as a
  secondary capability.
- Documentation site at https://charliek.github.io/codelens/.
