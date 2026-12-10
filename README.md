<p align="center"><img src="assets/icon.png" width="128" height="128" alt="Ttylde icon"></p>


# nebula (`nbl`)

A terminal tool that shows **what changes** in pending updates, not just version numbers. For each package, it reads the changelog between the installed version and the new one, presenting it in a report or a navigable list.

Currently supports **apt** (Debian, Ubuntu, and derivatives).

## Features

- **Report with a one-line changelog per package**, with changelogs downloaded in parallel.
- **Interactive list (TUI)**: scroll through packages with arrow keys and open the full changelog.
- **Single-package upgrade** directly from the TUI, with explicit confirmation.
- **Explicit configuration**: you decide which package managers to check, with no automatic detection.
- **Decoupled backends**: each manager is a module sharing the same interface, so adding a new one doesn't touch the rest of the program.
- **Isolated errors**: an unknown or broken manager is reported at the bottom of the report and skipped, while the others continue working normally.

## Installation

Requires Go 1.22 or higher, for building only. The result is a single binary with no runtime dependencies.

```bash
git clone <repository-url> nebula
cd nebula
go build -o nbl .
sudo mv nbl /usr/local/bin/
```

## Configuration

Create the `~/.config/nbl/config.toml` file:

```toml
[[manager]]
name = "apt"
backend = "apt"      # optional: defaults to the value of name

[[manager]]
name = "flatpak"
backend = "flatpak"
enabled = false      # optional: defaults to true (enabled)
```

Each `[[manager]]` block represents a package manager to check. If the specified `backend` does not exist, `nbl` reports it and moves on to the next one.

## Usage

```bash
nbl                  # report: updates with a one-line changelog each
nbl --fast           # fast report, versions only (no changelog downloads)
nbl show <package>   # full changelog for a package, in plain text
nbl show             # interactive list (requires a terminal)
nbl version
```

Example report:

```
apt (3 updates)
  openssl                      3.0.11-1 → 3.0.13-1   Fix CVE-2024-0002.
  curl                         7.88.1-10 → 7.88.1-11   New upstream release.
  firefox-esr                  115.6.0 → 115.7.0     New upstream release.
```

### Interactive List

| Key | Action |
|---|---|
| `↑` `↓` (or `k` `j`) | scroll through the list or changelog |
| `Enter` | open the package's changelog |
| `Esc` | return to the list |
| `q` | quit |

## Security

- The program is **read-only**: the only operation that modifies the system is upgrading a package, and it runs only after your confirmation.
- Commands are executed **without invoking a shell**, with separated arguments, and package names are validated.
- `sudo` is used solely for upgrading, and is always visible in the command displayed before confirmation.
- No code or backends are downloaded from the internet.

## Current Limitations

- Only works with **apt**.
- The report reflects the last `apt update` run: `nbl` does not refresh the package list on its own.
- Changelog quality depends on maintainers: many entries are brief, such as "New upstream release."
- Changelogs are re-downloaded on every run (an on-disk cache is planned).
- The `nbl config` command is yet to be implemented: for now, the configuration file must be written manually.

## Development

```bash
gofmt -l .
go vet ./...
go test -race ./...
```

## Future Ideas

- Initial setup wizard (`nbl config`) detecting managers found in `PATH`
- Backends for dnf, zypper, pacman, and Flatpak
- On-disk changelog caching
- `--json` output and external backends written in any language
- Vulnerability (CVE) data per package manager
