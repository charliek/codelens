# CodeLens CLI Reference

The CodeLens CLI provides a command-line interface for analyzing JVM bytecode. It manages the CodeLens server lifecycle and presents analysis results either as human-readable tables (in a terminal) or as JSON (when piped or with `--json`). See [Output formats](#output-formats).

## Installation

```bash
brew tap charliek/tap
brew install codelens
```

See [Installation](../getting-started/installation.md) for the JDK prerequisite,
standalone/manual layouts, and building from source. The server JAR is located
automatically — see [Server & JAR Discovery](../concepts/discovery.md).

## CLI to API Mapping

The CLI commands map to server API endpoints as follows:

| CLI Command | API Endpoint | Description |
|-------------|--------------|-------------|
| `codelens status` | `GET /admin/info` | Server status |
| `codelens project` | `GET /api/v1/project` | Project info |
| `codelens refresh` | `POST /api/v1/project/refresh` | Refresh scan |
| `codelens classes stats` | `GET /api/v1/stats` | Scan statistics |
| `codelens classes list` | `GET /api/v1/classes` | List classes |
| `codelens classes show` | `GET /api/v1/classes/{fqn}` | Class details |
| `codelens classes implementations` | `GET /api/v1/implementations/{fqn}` | Find implementations |
| `codelens classes hierarchy` | `GET /api/v1/hierarchy/{fqn}` | Class hierarchy |
| `codelens classes dependencies` | `GET /api/v1/dependencies/{fqn}` | Class dependencies |
| `codelens annotations usages` | `GET /api/v1/annotations/usages/{fqn}` | Annotation usages |
| `codelens methods search` | `GET /api/v1/methods` | Search methods |
| `codelens calls` | `GET /api/v1/calls/{fqn}` | Forward call sites |
| `codelens xref` | `GET /api/v1/xref/{typeFqn}` | Inverse cross-reference |
| `codelens deps` / `deps graph` | `GET /api/v1/graph` | Project dependency graph |
| `codelens deps foundation` | `GET /api/v1/graph/foundation` | Most depended-on classes |
| `codelens source show` | `GET /api/v1/source/{fqn}` | Get class source code |
| `codelens source method` | `GET /api/v1/source/{fqn}/method/{name}` | Get method source |
| `codelens lint check` | `POST /api/v1/ktlint/lint/file` or `lint/project` | Check style issues |
| `codelens lint format` | `POST /api/v1/ktlint/format/file` or `format/project` | Format files |

---

## Global Options

The [skill installer](#agent-skills) uses a boolean `--project` flag. Other commands
accept a Gradle project path.

| Option | Description |
|--------|-------------|
| `--project`, `-p` | Path to the target Gradle project (defaults to the current directory) |
| `--json` | Force JSON output (the default when stdout is not a TTY) |
| `--table` | Force human-readable table output (the default on a TTY) |
| `--help` | Show help for the command |

---

## Output formats

Every command renders its result in one of two ways:

- **Table** — a compact, human-readable layout (the default when stdout is a
  terminal). `source show`/`source method` print the actual source code;
  `deps graph` prints a summary plus the most depended-on classes.
- **JSON** — the full, stable, machine-readable payload (the default when stdout
  is **not** a terminal, e.g. piped or redirected).

The mode is chosen automatically by detecting whether stdout is a TTY, so
pipelines and scripts get JSON without any flag:

```bash
codelens classes list                      # table (in a terminal)
codelens classes list | jq '.classes'      # JSON (piped → auto-detected)
codelens classes list --json               # JSON, even in a terminal
codelens classes list --table | less       # table, even when piped
```

`--json` and `--table` are mutually exclusive. **Agents and scripts should pass
`--json` explicitly** — it is the canonical, stable contract; the table layout
is for humans and may change.

---

## Agent skills

`codelens skill` prints help. `codelens skill install` installs the five skills,
their reference files and the Spring Web helper from the binary. It works offline
without Java, a server, a Gradle project or a copy of the repository.

```bash
codelens skill install                     # user skills and Claude links
codelens skill install --no-claude         # user skills only
codelens skill install --project           # current directory, no links
codelens skill install --project --claude  # current directory with links
```

| Flag | Effect |
|------|--------|
| `--project` | Write to `./.agents/skills/<name>/` instead of `~/.agents/skills/<name>/`. Takes no path. Change directories first. |
| `--claude` | Create a relative link at `.claude/skills/<name>` in the selected scope. Enabled by default for user installs. |
| `--no-claude` | Leave Claude links untouched, including existing links. Mutually exclusive with `--claude`. |
| `--force` | Replace conflicting files, whole directories and foreign links across all five destinations and any requested links. Replacing a symlink leaves its target intact. |
| `--json` | Print one JSON object on stdout. Automatic when piped. |
| `--table` | Print one row per skill with its status, directory and optional link. Automatic on a terminal. Mutually exclusive with `--json`. |

### Updates and conflicts

After upgrading CodeLens, repeat the install command with the same scope and
link options. The CLI uses a `.codelens-managed` marker in each skill directory.
It refreshes changed or missing bundled files, **including local edits to those
files**. Keep customizations outside managed directories.

The installer checks all destinations before writing. An unmarked directory
(including a skills.sh copy), extra files or a foreign link stops the install.
Back up anything you want to keep before using `--force`. Project installs
reject symlinked parent directories. User installs support symlinked dotfiles.
Overlapping skill roots are refused even with `--force`. If a swap or link
verification fails, CodeLens attempts to restore the previous set and reports
any failed restore with its backup location.

The [Claude plugin](../getting-started/installation.md#install-the-skills)
provides namespaced commands. To keep it alongside the CLI-managed skills for
other agents, remove any previously created CodeLens links in `~/.claude/skills/`
and use `--no-claude` on future installs.

### Output and exit codes

`codelens skill install --json` returns a `skills` array and an optional
top-level `note` when the user has enabled the Claude plugin as well as links.
Each array entry contains the following fields.

| Field | Meaning |
|-------|---------|
| `skill`, `version` | Skill directory name and bundled CLI version |
| `scope` | `user` or `project` |
| `status` | `installed` for a fresh install, `updated` for changed files or links, `unchanged` when no write was needed |
| `dir` | Absolute path to the directory containing the real files |
| `files` | Relative paths of bundled files, excluding the management marker |
| `link`, `target` | Absolute Claude link path and its relative target, both omitted when links are disabled |

Exit code `0` means success (including help and unchanged installs), `1` means
installation failed, and `2` means invalid usage. In JSON mode a failure returns
an object with an `error` string on stdout.

### Checking and removing skills

`codelens skill status` shows what is installed and changes nothing.
`codelens skill uninstall` removes the five skills and the Claude links to them.
Both take `--project`, `--json` and `--table`.

```bash
codelens skill status
codelens skill uninstall
```

`uninstall` checks every skill first and removes all of them or none. A skill
that was edited, or that might have been, needs `--force`. One that CodeLens did
not write makes the command fail, even with `--force`, and nothing is removed. A
link that leads elsewhere stays.

Without `--force`, only the paths that were checked are deleted. A file that
another program adds to a skill in that moment stays, and the error says where.
With `--force`, files that can't be read go too.

`codelens skill status --json` returns `cli`, `version` (this binary's), `scope`,
a `skills` array, and `update` and `remove`, the commands to run for each as lists
of arguments. For installed skills, `update` keeps the links as they are: it
includes `--no-claude` when user skills have none, and `--claude` when project
skills have them. When only some skills have a link, `update` links them all.
Each array entry contains the following fields.

| Field | Meaning |
|-------|---------|
| `skill`, `dir` | Skill name and the absolute path to its directory |
| `state` | `managed` (CodeLens wrote it), `missing`, or `unmanaged` (something else is there) |
| `link` | The Claude link, when there is one and it leads to `dir` |
| `installed_version` | The CodeLens version that wrote the copy. Managed skills only |
| `edited` | Whether the files changed since. `null` when an older version wrote them and that can't be told. Managed skills only |
| `outdated` | Whether this binary ships other files than it last wrote, or, for a copy from before the SHA-256, than is there. Managed skills only |

`codelens skill uninstall --json` returns `cli`, `version`, `scope` and a `skills`
array with `skill`, `dir`, `status` (`removed` or `absent`) and, when a link was
removed, `link`.

Both commands exit with `0` on success, `1` on failure and `2` on invalid usage.
`status` succeeds whatever it finds. `uninstall` succeeds when there is nothing to
remove.

The `.codelens-managed` marker in each skill holds the version and a SHA-256 over
the installed files, so other tools can check for edits without running codelens.
Copies from versions before these commands lack the SHA-256 until the next install.
The [shared convention](https://github.com/charliek/agent-skills/blob/main/skills/cli-skills/SKILL.md)
defines both.

---

## Server lifecycle

These commands manage the CodeLens server.

### codelens start

Start the CodeLens server for a project.

```bash
codelens start [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--port` | auto | Port to use (auto-allocated if unset) |
| `--mode` | `auto` | Server mode: `auto`, `gradle`, or `jar` |
| `--project-java` | (resolved) | Java home for the target project's Gradle |
| `--timeout` | `180` | Startup timeout in seconds |
| `--server-jar` | (discovered) | Override path to `codelens-server-all.jar` |
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Start server for current directory
codelens start

# Start for a specific project
codelens start -p ~/work/my-project

# Start on a specific port
codelens start --port 9000

# Start using JAR mode
codelens start --mode jar
```

---

### codelens stop

Stop the CodeLens server for a project.

```bash
codelens stop [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--force` | `false` | Force kill if graceful shutdown fails |
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Stop server for current directory
codelens stop

# Force stop
codelens stop --force
```

---

### codelens status

Show server status for a project.

```bash
codelens status [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Example Output:**

```text
Project:  my-project
Path:     /home/user/work/my-project
Status:   READY
Mode:     gradle
Host:     127.0.0.1
Port:     61337
PID:      61340
Version:  0.1.0
Uptime:   5m 30s
Idle:     30s
```

---

### codelens restart

Restart the CodeLens server for a project.

```bash
codelens restart [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--mode` | (current) | Server mode: `auto`, `gradle`, or `jar` |
| `--project-java` | (resolved) | Java home for the target project's Gradle |
| `--timeout` | `180` | Startup timeout in seconds |
| `--server-jar` | (discovered) | Override path to `codelens-server-all.jar` |
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

---

### codelens refresh

Refresh the project scan (re-runs the bytecode analysis after code changes).

```bash
codelens refresh [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

---

### codelens list

List all running CodeLens servers. Does not require a project.

```bash
codelens list [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Example Output:**

```text
Project     Mode    Port   PID    Status
my-project  gradle  61337  61340  READY
other-proj  gradle  62001  62050  READY
```

---

## Code analysis

### codelens project

Show project information.

```bash
codelens project [OPTIONS]
```

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Example Output (JSON):**

```json
{
  "name": "my-project",
  "path": "/home/user/work/my-project",
  "status": "READY",
  "classCount": 150,
  "scannedAt": "2026-01-05T12:00:05.000000Z"
}
```

---

### Classes

All class analysis commands are under the `codelens classes` subcommand.

#### codelens classes list

List classes in the codebase with optional filtering.

```bash
codelens classes list [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--package` | Filter by package pattern (supports `*` wildcard) |
| `--name` | Filter by class name pattern (supports `*` wildcard) |
| `--annotation` | Filter to classes with this annotation |
| `--extends` | Filter to classes extending this class |
| `--implements` | Filter to classes implementing this interface |
| `--interfaces`, `-i` | Only show interfaces |
| `--include-libraries`, `-L` | Include library classes |
| `--page` | Page number (0-based, default: 0) |
| `--size` | Page size (default: 50) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# List all project classes
codelens classes list

# Find all classes in a package
codelens classes list --package "com.example.web.*"

# Find all implementations of an interface
codelens classes list --implements com.example.service.ProductService

# Find all classes with a given annotation
codelens classes list --annotation org.springframework.stereotype.Service

# Find all interfaces
codelens classes list --interfaces

# Include library classes
codelens classes list -L
```

**Example Output:**

```text
Classes (1-3 of 3) | Filter: package=com.example.web.*

┌─────────────────────────┬───────────┬─────────┬─────────┬────────┐
│ Name                    │ Type      │ Source  │ Methods │ Fields │
├─────────────────────────┼───────────┼─────────┼─────────┼────────┤
│ ProductController       │ class     │ PROJECT │ 5       │ 2      │
│ OrderController         │ class     │ PROJECT │ 4       │ 2      │
│ CustomerController      │ class     │ PROJECT │ 3       │ 1      │
└─────────────────────────┴───────────┴─────────┴─────────┴────────┘
```

---

#### codelens classes show

Show detailed information about a specific class.

```bash
codelens classes show <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Show class details
codelens classes show com.example.web.ProductController
```

**Example Output:**

```text
com.example.web.ProductController

Package:      com.example.web
Type:         class
Visibility:   PUBLIC
Source:       PROJECT
Extends:      com.example.web.BaseController
Annotations:  @RestController

Methods (2)
Name    Visibility  Return   Parameters
list    PUBLIC      List     -
create  PUBLIC      Product  ProductDto

Fields (2)
Name            Visibility  Type
productService  PRIVATE     ProductService
logger          PRIVATE     Logger
```

---

#### codelens classes stats

Show scan statistics for the codebase.

```bash
codelens classes stats [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Example Output:**

```text
Scan Statistics

Project Classes:      150
  - Interfaces:       25
  - Abstract Classes: 10
  - Enums:            8
  - Annotations:      3
Project Methods:      1200
Project Fields:       450
Library Classes:      2500
JDK Classes:          8000
Classpath Entries:    85
Resolved By:          Gradle Tooling API
Scan Duration:        1250ms
Scanned At:           2026-01-05T12:00:05.000Z
```

---

#### codelens classes implementations

Find all implementations of an interface or subclasses of a class.

```bash
codelens classes implementations <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified interface or class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--include-libraries`, `-L` | Include library classes |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Find all implementations of a project interface
codelens classes implementations com.example.service.ProductService

# Find implementations of a library interface (e.g. a Spring Data repository)
codelens classes implementations org.springframework.data.jpa.repository.JpaRepository

# Include library implementations
codelens classes implementations com.example.service.ProductService -L
```

**Example Output:**

```text
Implementations of com.example.service.ProductService
Total: 1 (1 direct, 0 indirect)

Class                                   Type   Direct  Source
com.example.service.ProductServiceImpl  class  yes     PROJECT
```

---

#### codelens classes hierarchy

Show the class hierarchy for a class.

```bash
codelens classes hierarchy <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Show hierarchy for a class
codelens classes hierarchy com.example.web.ProductController
```

**Example Output:**

```text
Hierarchy for com.example.web.ProductController

Parents:
  ├── java.lang.Object (class)
  │   └── com.example.web.BaseController (class)

com.example.web.ProductController (class)
```

---

#### codelens classes dependencies

Show dependencies for a class (incoming and outgoing).

```bash
codelens classes dependencies <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--include-libraries`, `-L` | Include library classes |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

This is the per-class view. For the whole-project graph, see [`codelens deps`](#codelens-deps).

**Examples:**

```bash
# Show dependencies
codelens classes dependencies com.example.web.ProductController

# Include library dependencies
codelens classes dependencies com.example.web.ProductController -L
```

**Example Output:**

```text
Dependencies for com.example.web.ProductController

Outgoing (this class depends on) (3):
Class                                Type              Location        Source
com.example.service.ProductService   FIELD_TYPE        productService  PROJECT
com.example.web.BaseController        EXTENDS           -               PROJECT
com.example.dto.ProductDto            METHOD_PARAMETER  create          PROJECT

Incoming (classes depending on this) (1):
Class                       Type        Location    Source
com.example.web.ApiGateway   FIELD_TYPE  controller  PROJECT

Incoming (0 classes depend on this):
```

**Dependency Types:**

| Type | Description |
|------|-------------|
| `EXTENDS` | Class extends another class |
| `IMPLEMENTS` | Class implements an interface |
| `FIELD_TYPE` | Field type reference |
| `METHOD_RETURN_TYPE` | Method return type |
| `METHOD_PARAMETER` | Method parameter type |
| `TYPE_REFERENCE` | Other type reference |

---

### Annotations

Commands for analyzing annotation usage are under `codelens annotations`.

#### codelens annotations usages

Find every place an annotation is applied — across class, method, constructor, field, and parameter
targets — with the matched annotation's typed attribute values inline.

```bash
codelens annotations usages <annotation-fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<annotation-fqn>` | Fully qualified annotation name |

**Options:**

| Option | Description |
|--------|-------------|
| `--scope` | Declaration sites to scan: `class`, `method`, `field`, `param`, or `all` (default: `all`) |
| `--include-libraries`, `-L` | Include library classes |
| `--page` | Page number (0-based, default: 0) |
| `--size` | Page size (default: 50) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

Each usage carries a `target` (`CLASS` / `METHOD` / `CONSTRUCTOR` / `FIELD` / `PARAMETER`), the member
identity, and the matched `annotation` with its typed `parameters`. **`--scope method` also surfaces
constructors** (as `<init>`, `target=CONSTRUCTOR`) — filter the JSON with `select(.target=="METHOD")` if
you want methods only. Matching is **meta-expanded**: querying a meta-annotation (e.g. `…RequestMapping`)
also matches `@GetMapping`/`@PostMapping` methods and returns the synthesized instance's attributes
(e.g. the HTTP verb). Source-retained annotations (`@Override`, Lombok) aren't in bytecode and never
appear. The response is paginated and includes a `countsByTarget` breakdown over the full result.

**Examples:**

```bash
# Everywhere @Service is used (default scope: all)
codelens annotations usages org.springframework.stereotype.Service

# Every @GetMapping method with its path
codelens annotations usages org.springframework.web.bind.annotation.GetMapping --scope method

# Every @Value field with its property key
codelens annotations usages org.springframework.beans.factory.annotation.Value --scope field

# Every @PreAuthorize method with its SpEL expression, extracted with jq
codelens annotations usages org.springframework.security.access.prepost.PreAuthorize --scope method --json \
  | jq -r '.usages[] | "\(.classSimpleName).\(.method)\t\(.annotation.parameters.value.value)"'
```

**Example Output:**

```text
Usages of @org.springframework.web.bind.annotation.GetMapping (2 total, scope=method)
METHOD=2

Target  Class              Member  Attributes
METHOD  ProductController  get     value=["/{id}"]
METHOD  ProductController  list    -
```

---

### Methods

Commands for searching methods are under `codelens methods`.

#### codelens methods search

Search methods across all classes.

```bash
codelens methods search [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--name`, `-n` | Filter by method name pattern (supports `*` wildcard) |
| `--return-type`, `-r` | Filter by return type FQN |
| `--annotation`, `-a` | Filter to methods with this annotation |
| `--class`, `-c` | Filter by containing class FQN |
| `--package` | Filter by containing package pattern |
| `--include-libraries`, `-L` | Include library classes |
| `--page` | Page number (0-based, default: 0) |
| `--size` | Page size (default: 50) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Find all methods returning java.util.List
codelens methods search --return-type java.util.List

# Find methods named "create"
codelens methods search --name create

# Find methods with a wildcard pattern
codelens methods search --name "get*"

# Find methods in a specific package
codelens methods search --package "com.example.web.*"

# Find methods with a specific annotation
codelens methods search --annotation org.springframework.web.bind.annotation.GetMapping
```

**Example Output:**

```text
Methods (1-3 of 3)

Class              Method   Return  Parameters
ProductController  list     List    -
OrderService       findAll  List    -
CustomerService    search   List    String
```

---

### Call sites

#### codelens calls

Extract, from bytecode, the invocations a class's methods make — the owner type
of each invoked method, the method name, its JVM descriptor, any constant
string/number/class arguments observed near the call, and the source line (when
debug info is present). These are raw call-site facts; the caller interprets
them.

```bash
codelens calls <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--method`, `-m` | Only show calls made by this method |
| `--descriptor` | JVM descriptor to disambiguate overloads (requires `--method`) |
| `--in-methods-returning` | Only call-sites inside methods returning this type (FQN) |
| `--in-methods-annotated` | Only call-sites inside methods annotated with this type (FQN) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

`--descriptor` only disambiguates a named method, so it must be used together
with `--method`. Passing it alone is rejected.

`--in-methods-returning` and `--in-methods-annotated` are post-extraction
filters that keep only call-sites whose **enclosing** method matches — by its
(erased) return type or by an annotation (meta-expanded, so `--in-methods-annotated
…GetMapping` matches `@GetMapping` handlers). They are ANDed when both are set and
compose with `--method`. They scope to **direct** call-sites in matching methods
(by the enclosing method's declared signature); they do not reach `lambda$…` bodies
or transitive callees.

Without `--method`, methods that make no calls are omitted. With `--method`, a
matching method is returned even when it makes no calls (one entry with an empty
`calls` list); an unknown method name yields no entries.

**Examples:**

```bash
# Show every call made by every method of a class
codelens calls com.example.web.ProductController

# Scope to a single method
codelens calls com.example.web.ProductController --method create

# Disambiguate an overloaded method by descriptor
codelens calls com.example.service.OrderService \
  --method process --descriptor "(Lcom/example/model/Order;)V"

# Blocking-in-reactive in one query: call-sites inside Mono/Flux handlers
codelens calls com.example.web.ReactiveController \
  --in-methods-returning reactor.core.publisher.Mono

# Call-sites inside @GetMapping handlers only
codelens calls com.example.web.ProductController \
  --in-methods-annotated org.springframework.web.bind.annotation.GetMapping
```

**Example Output (JSON):**

```json
{
  "fqn": "com.example.web.ProductController",
  "methods": [
    {
      "methodName": "create",
      "descriptor": "(Lcom/example/dto/ProductDto;)Lcom/example/model/Product;",
      "calls": [
        {
          "ownerType": "com.example.service.ProductService",
          "methodName": "create",
          "descriptor": "(Ljava/lang/String;D)Lcom/example/model/Product;",
          "isInterface": true,
          "constantArgs": [],
          "lineNumber": 37
        }
      ]
    }
  ],
  "totalCalls": 1
}
```

Each entry in `constantArgs` is a `{"kind": ..., "value": ...}` pair, where
`kind` is one of `STRING`, `INT`, `LONG`, `FLOAT`, `DOUBLE`, or `CLASS`.

---

### Cross-reference

#### codelens xref

Find everything across the project that references a type — the inverse of
`calls`. Reports who extends or implements it, holds it as a field, takes or
returns it, is annotated with it, instantiates it, or calls methods on it.
Results are grouped by kind, with `countsByKind` and `countsByPackage`
aggregates over the full result.

```bash
codelens xref <typeFqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<typeFqn>` | Fully qualified type name to cross-reference |

**Options:**

| Option | Description |
|--------|-------------|
| `--kind` | Restrict to one kind (see below) |
| `--scope-implementing` | Only count references from classes that implement (or extend) this type |
| `--include-libraries`, `-L` | Include references from library classes |
| `--page` | Page number (0-based, default: 0) |
| `--size` | Page size (default: 50) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Reference Kinds (`--kind`):**

| Kind | Description |
|------|-------------|
| `EXTENDS` | Referencing class extends the target type |
| `IMPLEMENTS` | Referencing class implements the target interface |
| `FIELD` | Referencing class has a field of the target type |
| `PARAM` | A method/constructor takes the target type as a parameter |
| `RETURN` | A method returns the target type |
| `ANNOTATION` | The referencing class/member is annotated with the target type |
| `INSTANTIATION` | The referencing class instantiates the target type (`new`) |
| `CALL_RECEIVER` | The referencing class invokes a method on the target type |

The signature-level kinds (`EXTENDS`, `IMPLEMENTS`, `FIELD`, `PARAM`, `RETURN`,
`ANNOTATION`) honor `--include-libraries`. The bytecode-level kinds
(`INSTANTIATION`, `CALL_RECEIVER`) always scan project classes only.

**Examples:**

```bash
# Everything that references a type
codelens xref javax.sql.DataSource

# Only the classes that take it as a field
codelens xref javax.sql.DataSource --kind FIELD

# Only references from classes implementing a given interface
codelens xref com.example.model.Product --scope-implementing com.example.service.ProductService
```

**Example Output (JSON):**

```json
{
  "typeFqn": "javax.sql.DataSource",
  "references": [
    {
      "fromFqn": "com.example.service.InventoryService",
      "fromSimpleName": "InventoryService",
      "fromSource": "PROJECT",
      "kind": "FIELD",
      "member": "dataSource",
      "detail": "javax.sql.DataSource",
      "lineNumber": null
    },
    {
      "fromFqn": "com.example.service.InventoryService",
      "fromSimpleName": "InventoryService",
      "fromSource": "PROJECT",
      "kind": "CALL_RECEIVER",
      "member": "stockLevel",
      "detail": "getConnection",
      "lineNumber": 25
    }
  ],
  "totalCount": 4,
  "page": 0,
  "pageSize": 50,
  "totalPages": 1,
  "countsByKind": { "FIELD": 1, "PARAM": 1, "RETURN": 1, "CALL_RECEIVER": 1 },
  "countsByPackage": { "com.example.service": 3, "com.example.config": 1 },
  "appliedFilter": { "includeLibraries": false, "kind": null, "scopeImplementing": null }
}
```

`countsByKind` is computed over the full result before any `--kind` filter, so
it always shows the complete breakdown.

---

### Dependency graph

#### codelens deps

Emit the project-wide dependency graph: every project class as a node, and every
project-to-project dependency as a directed edge. Run with no subcommand it
behaves like [`deps graph`](#codelens-deps-graph).

```bash
codelens deps [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--format`, `-f` | Output format: `json` (default) or `dot` |
| `--output`, `-o` | Write to this file instead of stdout |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Emit the dependency graph as JSON
codelens deps

# Emit Graphviz DOT
codelens deps --format dot

# Render with Graphviz
codelens deps --format dot -o graph.dot
dot -Tsvg graph.dot -o graph.svg
```

---

#### codelens deps graph

The project-wide dependency graph (same data as bare `codelens deps`).

```bash
codelens deps graph [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--format` | Output format: `json` (default) or `dot` |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Example Output (JSON):**

```json
{
  "nodes": [
    {
      "fqn": "com.example.service.ProductService",
      "simpleName": "ProductService",
      "packageName": "com.example.service",
      "inDegree": 5,
      "outDegree": 0
    }
  ],
  "edges": [
    {
      "source": "com.example.web.ProductController",
      "target": "com.example.service.ProductService",
      "type": "FIELD_TYPE"
    }
  ],
  "nodeCount": 18,
  "edgeCount": 31
}
```

**Example Output (DOT):**

```dot
digraph dependencies {
  rankdir=LR;
  node [shape=box, style=rounded];

  "com.example.web.ProductController" [label="ProductController"];
  "com.example.service.ProductService" [label="ProductService"];

  "com.example.web.ProductController" -> "com.example.service.ProductService" [style=solid];
}
```

---

#### codelens deps foundation

List the "foundation" classes — the project classes the most other project
classes depend on, ranked by in-degree. A quick way to find the load-bearing
types in an unfamiliar codebase.

```bash
codelens deps foundation [OPTIONS]
```

**Options:**

| Option | Description |
|--------|-------------|
| `--min-dependents` | Minimum number of dependents to qualify (default: 2) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Most depended-on classes
codelens deps foundation

# Only classes with at least 5 dependents
codelens deps foundation --min-dependents 5
```

**Example Output (JSON):**

```json
{
  "foundationClasses": [
    {
      "fqn": "com.example.service.ProductService",
      "simpleName": "ProductService",
      "packageName": "com.example.service",
      "dependentCount": 5,
      "dependents": [
        "com.example.report.ReportGenerator",
        "com.example.service.OrderService",
        "com.example.service.ProductServiceImpl",
        "com.example.web.ProductController"
      ]
    }
  ],
  "count": 8
}
```

---

### Source

Commands for viewing source code are under `codelens source`. Source can be
retrieved for project classes, library classes (from source JARs or
decompilation), and JDK classes (from `src.zip`).

#### codelens source show

View source code for a class. Supports project classes, library classes, and JDK
classes.

```bash
codelens source show <fqn> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |

**Options:**

| Option | Description |
|--------|-------------|
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# View project class source
codelens source show com.example.web.ProductController

# View library source (from source JAR or decompiled)
codelens source show com.google.common.collect.ImmutableList

# View JDK source (from src.zip)
codelens source show java.util.HashMap
```

---

#### codelens source method

View source code for a specific method.

```bash
codelens source method <fqn> <method> [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `<fqn>` | Fully qualified class name |
| `<method>` | Method name |

**Options:**

| Option | Description |
|--------|-------------|
| `--param-types` | Comma-separated parameter types for disambiguation |
| `--context`, `-c` | Number of context lines before/after the method (default: 0) |
| `--project`, `-p` | Project directory |
| `--json` / `--table` | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# View a method's source
codelens source method com.example.web.ProductController create

# Add context lines
codelens source method com.example.web.ProductController create --context 5

# Disambiguate an overloaded method
codelens source method com.example.service.ProductService create --param-types String,double
```

---

## Kotlin tooling

Commands for linting and formatting Kotlin code are under `codelens lint`.

### codelens lint check

Check Kotlin files for style issues using ktlint.

```bash
codelens lint check [FILE] [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `FILE` | Optional file to check (checks the whole project if omitted) |

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--pattern` | - | Glob pattern to filter files (project mode only) |
| `--include-tests` | `true` | Include test sources (project mode only) |
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Check all Kotlin files in the project
codelens lint check

# Check a single file
codelens lint check src/main/kotlin/App.kt

# Check with a pattern filter
codelens lint check --pattern "*.kt"

# Exclude test files
codelens lint check --include-tests=false
```

**Example Output:**

```text
Lint: /home/user/work/my-project
Scanned 10 file(s); 1 with violations; 3 total.

src/main/kotlin/sample/BadFormatting.kt
Pos   Rule              Detail
1:17  standard:spacing  Missing space before '{'
2:10  standard:spacing  Missing space around '='
3:7   standard:spacing  Missing space after 'if'
```

**Exit Codes:**

- Exit code 0: No style issues found
- Exit code 1: Style issues found

---

### codelens lint format

Format Kotlin files using ktlint. Writes changes to disk by default; use
`--dry-run` to preview without modifying files.

```bash
codelens lint format [FILE] [OPTIONS]
```

**Arguments:**

| Argument | Description |
|----------|-------------|
| `FILE` | Optional file to format (formats the whole project if omitted) |

**Options:**

| Option | Default | Description |
|--------|---------|-------------|
| `--pattern` | - | Glob pattern to filter files (project mode only) |
| `--include-tests` | `true` | Include test sources (project mode only) |
| `--dry-run`, `-n` | `false` | Show changes without writing them |
| `--project`, `-p` | `.` | Project directory |
| `--json` / `--table` | - | Force JSON / table output (default: auto by TTY) |

**Examples:**

```bash
# Format all Kotlin files in the project
codelens lint format

# Format a single file
codelens lint format src/main/kotlin/App.kt

# Preview what would be changed (dry run)
codelens lint format --dry-run

# Format excluding test files
codelens lint format --include-tests=false
```

**Example Output (project):**

```text
Format: /home/user/work/my-project
Scanned 10 file(s); 2 with changes.
  src/main/kotlin/sample/BadFormatting.kt
  src/main/kotlin/sample/AnotherFile.kt
```

For a single file with `--dry-run`, the table prints the reformatted source as a
preview (the file is not written); use `--json` for the `formattedContent` field.

---

## Common Workflows

### Map an Unfamiliar Codebase

```bash
# Navigate to your project
cd ~/work/my-app

# Build the project first (required for bytecode analysis)
./gradlew build

# Start CodeLens
codelens start

# Find the load-bearing classes (most depended-on)
codelens deps foundation

# See the whole dependency graph
codelens deps --format dot -o graph.dot

# Find implementations of a key interface
codelens classes implementations com.example.service.ProductService

# See what a class calls
codelens calls com.example.web.ProductController

# Find every reference to a type
codelens xref com.example.model.Product
```

### Trace a Type Through the Code

```bash
# Who references this type, and how?
codelens xref javax.sql.DataSource

# Narrow to just the fields holding it
codelens xref javax.sql.DataSource --kind FIELD

# What does a specific method actually call?
codelens calls com.example.service.InventoryService --method stockLevel
```

### Map Class Dependencies

```bash
# Show what a class depends on
codelens classes dependencies com.example.web.ProductController

# Show what depends on a service
codelens classes dependencies com.example.service.ProductService

# View the full hierarchy
codelens classes hierarchy com.example.service.ProductServiceImpl
```

### Export Data for Processing

```bash
# Export classes in a package as JSON
codelens classes list --package "com.example.web.*" --json > controllers.json

# Export the dependency graph as JSON
codelens deps --json > graph.json

# Use with jq for filtering
codelens classes list --json | jq '.classes[] | select(.methodCount > 10)'
```

---

## Additional commands

### codelens version

Show the CLI version.

```bash
codelens version
```

**Example Output:**

```text
codelens-cli 0.1.0
```

---

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `CODELENS_SERVER__MODE` | `auto` | Server mode: `auto`, `gradle`, or `jar` |
| `CODELENS_SERVER__IDLE_TIMEOUT` | `30m` | Auto-shutdown timeout |
| `CODELENS_SERVER__HOST` | `127.0.0.1` | Server bind address |
| `CODELENS_SERVER__PORT_RANGE__START` | `61000` | Port range start (scanned from a randomized offset) |
| `CODELENS_SERVER__PORT_RANGE__END` | `65535` | Port range end |
| `CODELENS_JAVA_HOME` | (system) | JAVA_HOME override for the server JVM |
| `CODELENS_REPO_PATH` | (auto-detect) | Path to CodeLens repository |

---

## Exit Codes

| Code | Description |
|------|-------------|
| 0 | Success |
| 1 | General error |
| 2 | Invalid usage (unknown command/flag, bad arguments) |
| 3 | Project not found (no `build.gradle`/`build.gradle.kts`) |
| 4 | Server error |
| 5 | Timeout |
| 6 | Connection error |
| 7 | Server not running |
