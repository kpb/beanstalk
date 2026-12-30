<img src="beanstalk.jpg" alt="Beanstalk" width="720">

[![License][license-badge]][license]
[![Latest release][release-badge]][latest-release]
[![Tests][tests-badge]][tests-workflow]
[![Go version][go-badge]][go-mod]

# Beanstalk

Beanstalk is an independent, terminal-native implementation of the [Beans][beans] task
format. It stores tasks as Markdown files with YAML front matter, keeping project work readable, reviewable, and version
controlled alongside source code. It works equally well for an individual developer, a team, and coding agents.

Beanstalk provides a Cobra-based CLI with text and JSON output, plus a Bubble Tea terminal UI for browsing tasks,
claiming todo work, and changing task status. It reads and writes the current Beans on-disk format without bundling
Beans' web, server, GraphQL, agent, or worktree features.

Unknown front-matter values are preserved on task updates for Beans-format compatibility, although YAML formatting,
comments, and front-matter line endings may change. Beanstalk validates its supported metadata and task hierarchy when
loading project task lists and milestones.

## Architecture Decisions

See [Architecture Decision Records][architecture-decisions] for the project's durable technical decisions.

## Install

Install the latest release on Linux or macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/kpb/beanstalk/main/install.sh | sh
```

The installer verifies the release archive against `checksums.txt` and installs to `$HOME/.local/bin` by default. Ensure
that directory is on your `PATH`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

Set `INSTALL_DIR` to a writable directory to install elsewhere, or `VERSION` to install a specific release:

```bash
curl -fsSL https://raw.githubusercontent.com/kpb/beanstalk/main/install.sh | INSTALL_DIR=/usr/local/bin sh
curl -fsSL https://raw.githubusercontent.com/kpb/beanstalk/main/install.sh | VERSION=v0.3.0 sh
```

The installer requires a POSIX shell, `awk`, `curl`, `install`, `mkdir`, `mktemp`, `rm`, `tar`, `uname`, and either
`sha256sum` or `shasum`.

### Homebrew

Install the latest release from the project tap:

```bash
brew tap kpb/tap
brew install beanstalk
```

### Verify Release Provenance

Release archives from v0.4.0 onward include GitHub build attestations. After downloading an archive, optionally verify
that it was built by Beanstalk's release workflow with the GitHub CLI:

```bash
gh attestation verify beanstalk_0.4.0_darwin_arm64.tar.gz \
  -R kpb/beanstalk \
  --signer-workflow kpb/beanstalk/.github/workflows/release.yml
```

This provenance check is optional and requires `gh`. The installer always verifies the archive's SHA-256 checksum.

On Windows, download the ZIP archive for your platform from the [latest release][latest-release], extract it, and place
`beanstalk.exe` on your `PATH`.

```bash
beanstalk version
```

### Upgrade

On interactive startup, the TUI checks GitHub for newer stable releases in the background at most once every 24 hours.
If a newer version is available, the notice links here. Press `x` from the task list to dismiss it.

- **Install script (Linux or macOS):** Rerun the [install command](#install) without a `VERSION` override. If you used
  a custom `INSTALL_DIR`, pass the same directory again.
- **Homebrew:** Run `brew upgrade beanstalk`.
- **Manual installation:** Download the archive for your platform from [GitHub Releases][latest-release], extract it,
  and replace the existing `beanstalk` or `beanstalk.exe` with the new binary.

## Agent Setup

Add the following instruction to your project's `AGENTS.md`, `CLAUDE.md`, or equivalent agent guidance file:

```md
**IMPORTANT**: Before you do anything else, run `beanstalk prime` and follow its output.
```

`beanstalk prime` provides the implemented task-tracking workflow for coding agents. Beanstalk does not provide agent
plugins or automatic hooks.

Beanstalk dogfoods this workflow: this repository tracks its own project work as version-controlled Beans-format task
files.

## Why?

I/Kenneth enjoy using the Beans project but there are some missing features that are important to me.

The [Beans][beans] TUI is not a priority, and the project has hinted that it may move in
another direction entirely. The Beanstalk TUI will be a first-class feature, allowing users to manage their tasks
outside agent workflows.

Beyond the TUI, I want task tracking to work naturally with coding agents. Beanstalk provides a local, scriptable CLI
with JSON output and atomic claims, while `prime` gives agents project-specific guidance that teams can easily override
via configuration. The goal is a focused native tool that keeps task history readable and reviewable alongside the code.

A fresh implementation is simpler to evolve than maintaining a long-lived fork. Beanstalk preserves compatibility with
the Beans task-file format while allowing its terminal, agent, and TUI workflows to develop independently.

## Use

### CLI

Use the CLI to create, organize, inspect, and update Beans-format tasks. It provides text and JSON output for people,
scripts, and coding agents. Archived tasks can still be inspected by ID, but cannot be updated or claimed.
New tasks default to `normal` priority, which is also reported by `create --json`.

```bash
source <(beanstalk completion bash)
beanstalk init
beanstalk list --status todo
beanstalk search "login" --json
beanstalk update project-a1b2 --body "Describe the task."
beanstalk archive
```

If `init` fails while writing its files, it removes the files it created so initialization can be retried.

[Read the CLI guide][cli-guide] for commands, shell completion, task hierarchies, milestone progress, JSON output, and
agent workflow.

### TUI

Use the TUI to browse and search the task hierarchy, inspect task details, claim selected todo tasks, and change task
status. Press `e` to edit the selected task file with `$EDITOR` (or `$VISUAL` when `$EDITOR` is unset).

```bash
beanstalk
```

`beanstalk tui` remains available for explicit TUI launches. [Read the TUI guide][tui-guide] for navigation keys, task
mutations, displayed details, and terminal behavior.

## Development

Requires Go 1.26 or newer.

To develop in a VS Code dev container, install Docker and the Dev Containers extension, open this repository in VS Code,
and run **Dev Containers: Reopen in Container**. The container provides Go 1.26 and the Go extension; it downloads Go
modules when created. Run the commands below in the container's terminal.

```bash
go test ./...
go vet ./...
go run ./cmd/beanstalk version
```

CI runs tests, vet, and a native build on Linux, macOS, and Windows. The executable TUI smoke test runs on Linux and
macOS through a pseudoterminal; Windows receives the native task-file, locking, and executable build coverage.

## License

Beanstalk is licensed under the GNU General Public License, version 3. See [LICENSE][license].

<!-- ref links ordered alphabetically -->
[architecture-decisions]: docs/adr/
[beans]: https://github.com/hmans/beans
[cli-guide]: docs/cli.md
[go-badge]: https://img.shields.io/badge/Go-1.26-00ADD8?logo=go
[go-mod]: go.mod
[latest-release]: https://github.com/kpb/beanstalk/releases/latest
[license-badge]: https://img.shields.io/github/license/kpb/beanstalk
[license]: LICENSE
[release-badge]: https://img.shields.io/github/v/release/kpb/beanstalk
[tests-badge]: https://github.com/kpb/beanstalk/actions/workflows/test.yml/badge.svg
[tests-workflow]: https://github.com/kpb/beanstalk/actions/workflows/test.yml
[tui-guide]: docs/tui.md
