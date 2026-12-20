# Installation

codelens ships as two artifacts that travel together: the `codelens` CLI binary
and the `codelens-server-all.jar` server. The server runs on a **JDK 25+**, which
you provide.

## Homebrew (recommended)

```bash
brew tap charliek/tap
brew install codelens
```

This installs the `codelens` binary and the server JAR. The CLI finds the JAR
automatically (it sits next to the binary — see
[Server & JAR Discovery](../concepts/discovery.md)).

## Linux packages

=== "Ubuntu / Pop!_OS (apt)"

    On 24.04+ (`amd64`, `arm64`), from the
    [apt-charliek](https://github.com/charliek/apt-charliek) repo:

    ```bash
    sudo install -d -m 0755 /etc/apt/keyrings
    curl -fsSL https://apt.stridelabs.ai/pubkey.gpg | \
      sudo tee /etc/apt/keyrings/apt-charliek.gpg > /dev/null
    echo 'deb [signed-by=/etc/apt/keyrings/apt-charliek.gpg] https://apt.stridelabs.ai noble main' | \
      sudo tee /etc/apt/sources.list.d/apt-charliek.list
    sudo apt update && sudo apt install codelens
    ```

=== "Arch Linux / Omarchy (pacman)"

    On `x86_64` and `aarch64`, from the stridelabs pacman repo. Add the repo once:

    ```bash
    # One-time: add the stridelabs pacman repo
    curl -fsSL https://pkgs.stridelabs.ai/pubkey.asc | sudo pacman-key --add -
    FPR=$(curl -fsSL https://pkgs.stridelabs.ai/pubkey.asc | gpg --show-keys --with-colons | awk -F: '/^fpr:/ { print $10; exit }')
    sudo pacman-key --lsign-key "$FPR"
    printf '[stridelabs]\nServer = https://pkgs.stridelabs.ai/arch/$arch\n' | \
      sudo tee /etc/pacman.d/stridelabs.conf >/dev/null
    grep -qxF 'Include = /etc/pacman.d/stridelabs.conf' /etc/pacman.conf || \
      printf '\nInclude = /etc/pacman.d/stridelabs.conf\n' | sudo tee -a /etc/pacman.conf >/dev/null
    ```

    Then install. On Omarchy, use `omarchy update` rather than `pacman -Syu`
    (Omarchy blocks a direct upgrade):

    ```bash
    omarchy update && omarchy pkg add codelens
    ```

    On plain Arch:

    ```bash
    sudo pacman -Syu codelens
    ```

    Omarchy rewrites `/etc/pacman.conf` when you switch channels, dropping the
    `Include` line;
    [apt-charliek](https://github.com/charliek/apt-charliek#arch-linux--omarchy-pkgsstridelabsai)
    has a hook that puts it back.

Neither package depends on a JDK: engineers usually have one from mise or
SDKMAN already. If you don't, install one as below, or a system JRE
(`openjdk-25-jre-headless` on apt, `jre25-openjdk-headless` on Arch), which
codelens finds in `/usr/lib/jvm`.

## Provide a JDK 25+

The server needs a JDK 25 or newer at runtime. codelens auto-discovers JDKs from
**mise**, **SDKMAN**, **Homebrew** and `/usr/lib/jvm` (Linux) and runs the
server on the newest it finds in the supported range (25–27). Install one if you
don't have it:

=== "mise"

    ```bash
    mise use -g java@corretto-25
    ```

=== "SDKMAN"

    ```bash
    curl -s "https://get.sdkman.io" | bash
    sdk install java 25.0.5.1.2-amzn
    ```

=== "Homebrew"

    ```bash
    brew install openjdk@25
    ```

If you prefer to point at a specific JDK, set `CODELENS_JAVA_HOME` (or
`JAVA_HOME`) to a JDK 25+ home. See [JDK Resolution](../concepts/jdk-resolution.md)
for the full resolution order and the floor/ceiling rules.

!!! note "Analyzing a target project may need its own JDK"

    The server JVM runs codelens itself. A target project built with an older
    Gradle may additionally need its own JDK to resolve the classpath; codelens
    auto-discovers that too. See [JDK Resolution](../concepts/jdk-resolution.md).

## Verify

```bash
codelens version
```

## Install the skills

The five agent skills cover JVM analysis, source lookup, Kotlin linting,
Ratpack and Spring Web. They run the CodeLens CLI, so install it first.
Choose one method to manage each copy.

=== "Bundled with the CLI"

    Install all five skills offline. Repeat the same command after upgrading
    CodeLens to refresh the managed files.

    ```bash
    codelens skill install
    ```

    The CLI writes to `~/.agents/skills/` and creates one relative link per
    skill in `~/.claude/skills/`. If you already use the Claude Code plugin,
    add `--no-claude` to skip those links.

    For a single checkout, run `codelens skill install --project` in the
    checkout root. Add `--claude` if you also want project links.
    See [Agent skills](../reference/cli.md#agent-skills) for conflict handling
    and JSON output.

=== "Any agent (skills.sh)"

    Use skills.sh to select individual skills and agent destinations from the
    repository. Append `--list` to preview the available skills.

    ```bash
    npx skills add charliek/codelens
    ```

=== "Claude Code plugin"

    The plugin uses names such as `codelens:codelens-jvm-analysis`.

    ```text
    /plugin marketplace add charliek/codelens
    /plugin install codelens@codelens
    ```

What the skills do — composing the general primitives into framework-specific
analysis — is covered in [Framework Analysis](../concepts/framework-analysis.md).

## Manual / standalone install

You don't need Homebrew. Put the `codelens` binary on your `PATH` and make the
server JAR discoverable in one of these ways:

| Method | How |
|--------|-----|
| Alongside the binary | Place `codelens-server-all.jar` in `../libexec/` (or `../lib/codelens/`) relative to the binary |
| Home directory | Place it at `~/.codelens/codelens-server-all.jar` |
| Environment variable | `export CODELENS_SERVER_JAR=/path/to/codelens-server-all.jar` |

Download both from the [GitHub releases](https://github.com/charliek/codelens/releases).
The full priority order is documented in [Server & JAR Discovery](../concepts/discovery.md).

## From source

See [Development → Setup](../development/setup.md) to build the CLI and server
from a checkout.
