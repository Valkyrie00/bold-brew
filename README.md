<div align="center">
  <img src="docs/assets/logo/bbrew-logo-rounded.png" alt="Bold Brew Logo" width="180" height="180">
  <h1>Bold Brew</h1>
  <p><strong>A modern Terminal UI for Homebrew, Flatpak, and Mac App Store</strong></p>

  ![GitHub release](https://img.shields.io/github/v/release/Valkyrie00/bold-brew)
  ![License](https://img.shields.io/github/license/Valkyrie00/bold-brew)
  ![Build](https://img.shields.io/github/actions/workflow/status/Valkyrie00/bold-brew/release.yml)
  ![Quality](https://github.com/Valkyrie00/bold-brew/workflows/Quality/badge.svg)
  ![Security](https://github.com/Valkyrie00/bold-brew/workflows/Security/badge.svg)
  ![Downloads](https://img.shields.io/github/downloads/Valkyrie00/bold-brew/total)
  ![Homebrew Installs](https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fformulae.brew.sh%2Fapi%2Fformula%2Fbbrew.json&query=%24.analytics.install.30d.bbrew&label=homebrew%20installs%20%2830d%29&logo=homebrew&color=FBB040)

  [Website](https://bold-brew.com/) · [Changelog](https://github.com/Valkyrie00/bold-brew/releases) · [Report Bug](https://github.com/Valkyrie00/bold-brew/issues/new?labels=bug) · [Request Feature](https://github.com/Valkyrie00/bold-brew/issues/new?labels=enhancement)

</div>

---

<div align="center">
  <img src="docs/assets/demo.gif" alt="Bold Brew Demo" width="800">
  <p><em>Browse, search, filter, and manage thousands of packages without leaving the terminal</em></p>
</div>

---

## Why Bold Brew?

Homebrew is powerful, but managing hundreds of packages from the command line is tedious. Bold Brew gives you a **visual interface** to browse, search, and manage everything — formulae, casks, Flatpak apps, and Mac App Store apps — from a single keyboard-driven TUI.

- **See everything at a glance** — installed status, outdated packages, download popularity
- **Curate with Brewfiles** — load local or remote Brewfiles for themed package collections
- **Act in bulk** — select several packages with `Space` and install, update, remove, or pin them together
- **Stay secure** — scan formulae for CVEs with one keystroke
- **Works with Homebrew 4, 5, and 6** — leverages the latest features automatically

---

<div align="center">

### Official Homebrew TUI for Project Bluefin

Bold Brew is the **official Terminal UI** for managing Homebrew in [**Project Bluefin**](https://projectbluefin.io/) and [**Aurora**](https://getaurora.dev), next-generation Linux desktops serving tens of thousands of users worldwide.

*"This application features full package management for homebrew in a nice nerdy interface"*
— [Bluefin Documentation](https://docs.projectbluefin.io/command-line/)

[![Project Bluefin](https://img.shields.io/badge/Featured_in-Project_Bluefin-0091e2?style=for-the-badge&logo=linux)](https://projectbluefin.io/)
[![Aurora](https://img.shields.io/badge/Featured_in-Aurora-9b59b6?style=for-the-badge&logo=linux)](https://getaurora.dev)
[![Universal Blue](https://img.shields.io/badge/Part_of-Universal_Blue-5865f2?style=for-the-badge)](https://universal-blue.org/)

</div>

---

## Features

### Package Management
Manage **Homebrew formulae**, **casks**, **Flatpak**, and **Mac App Store** apps from one interface. Install, update, and remove packages with confirmation dialogs and real-time streaming output. On Linux with Flatpak installed, the Flathub apps `[P]` are listed next to Homebrew packages by their app names, no Brewfile needed.

### Multi-Select and Pinning
Press `Space` to select packages (the cursor moves to the next row and a `Selected: N` counter appears), then `i`, `u`, or `r` to act on all of them at once, after a confirmation that lists their names. The selection survives searching, filtering, and sorting; `Esc` clears it. Press `t` to pin or unpin with `brew pin`: pinned packages are marked `(pinned)` and skipped by update and remove (pinning casks needs Homebrew 5.1.12+).

### Discovery and Filtering
Fast search across 15,000+ packages (matches name, display name, and description). Filter by installed, outdated, leaves, casks, formulae, or Flatpaks, and hide packages Homebrew marks as unsupported on your OS or CPU architecture. Sort by downloads, name, or type. See type indicators `[F]` `[C]` `[M]` `[P]` at a glance, and open a package's homepage with `h`.

### Brewfile Workflows
Load Brewfiles from local paths or remote URLs. Batch install/remove entire collections. Supports `brew`, `cask`, `tap`, `mas`, and `flatpak` entries: Mac App Store apps show up in Brewfile mode through their `mas` entries, and tap packages can be listed by full name (`user/repo/name`). Like `brew bundle`, tap lines accept a clone URL and `trusted: true` (Homebrew 7 only loads trusted taps). Taps listed in a remote Brewfile are added only after you confirm. Export your installed Homebrew formulae and casks (with their taps) to `~/Brewfile` with one keystroke; bbrew asks before overwriting an existing file.

### Security and Health
On-demand **vulnerability scanning** of the highlighted formula via `brew vulns` (press `v`), with results sorted by severity. Deprecated and disabled package warnings with replacement suggestions. Works with Homebrew 6 and 7, including ask mode and tap trust (through `trusted: true` on tap lines).

---

## Installation

### Quick Install (Recommended)

Install Homebrew + Bold Brew with a single command:

```sh
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Valkyrie00/bold-brew/main/install.sh)"
```

### Via Homebrew

```sh
brew install bbrew
```

> [!WARNING]
> **The `valkyrie00/bbrew` tap is deprecated.** Bold Brew is available in the official `homebrew/core` and the tap no longer receives updates.
> If you installed via `brew install valkyrie00/bbrew/bbrew`, run `brew update` and Homebrew will migrate you to the core formula automatically. To migrate manually:
>
> ```sh
> brew uninstall valkyrie00/bbrew/bbrew && brew untap valkyrie00/bbrew && brew install bbrew
> ```

### Manual Download

Grab the latest binary from the [releases page](https://github.com/Valkyrie00/bold-brew/releases).

---

## Quick Start

```sh
# Browse all packages
bbrew

# Load a Brewfile (local or remote)
bbrew -f ~/Brewfile
bbrew -f https://raw.githubusercontent.com/user/repo/main/Brewfile
```

See the `examples/` directory for sample Brewfiles: `all.brewfile` (CLI tools, casks, and Mac App Store apps), `ide.Brewfile` (Linux IDE casks from the `ublue-os/tap` tap), `linux.brewfile` (Homebrew plus Flatpak apps), and `mas.brewfile` (Mac App Store apps).

---

<details>
<summary><strong>Keyboard Shortcuts</strong></summary>

### Navigation

| Key | Action |
|-----|--------|
| `/` | Search packages |
| `↑/↓` or `j/k` | Navigate list |
| `Esc` | Back to table; on the table, clears the selection |
| `?` | Help screen (scroll with `↑/↓`, `j/k`, `PgUp/PgDn`, `Home/End`; any other key or a click closes it, the mouse wheel scrolls) |
| `q` | Quit |

### Filters and Sorting

| Key | Action |
|-----|--------|
| `f` | Toggle installed |
| `o` | Toggle outdated |
| `l` | Toggle leaves |
| `p` | Toggle this OS only (hide packages Homebrew marks as unsupported on this OS or CPU architecture; installed packages stay visible) |
| `c` | Toggle casks |
| `F` | Toggle formulae |
| `P` | Toggle Flatpaks (Linux) |
| `s` | Cycle sort (Downloads → Name → Type). The list starts sorted by downloads, a Brewfile by name |

### Package Operations

| Key | Action |
|-----|--------|
| `Space` | Select/unselect package for bulk `i`/`u`/`r`/`t` (`Esc` clears) |
| `i` | Install the highlighted or selected packages |
| `u` | Update the highlighted or selected packages |
| `r` | Remove the highlighted or selected packages |
| `t` | Pin/unpin: a pinned package stays at its version; update and remove skip it (casks need Homebrew 5.1.12+) |
| `v` | Vulnerability scan of the highlighted formula |
| `h` | Open package homepage |
| `e` | Export installed Homebrew packages to ~/Brewfile (asks before overwriting) |
| `Ctrl+U` | Update all (Homebrew, then Flatpak if installed) |

### Brewfile Mode

| Key | Action |
|-----|--------|
| `Ctrl+A` | Install all from Brewfile |
| `Ctrl+R` | Remove all from Brewfile |

</details>

---

## Screenshots

<div align="center">
  <img src="docs/assets/screenshots/bbrew-search-screenshot.png" alt="Search" width="800">
  <p><em>Fast search across all packages</em></p>

  <img src="docs/assets/screenshots/bbrew-brewfile-screenshot.png" alt="Brewfile Mode" width="800">
  <p><em>Brewfile mode with curated package selection</em></p>
</div>

---

## Compatibility

| Homebrew | Support | Highlights |
|----------|---------|------------|
| 4.x – 5.x | Full | JSON v1 API, standard operations |
| **6.0+** | Full + Enhanced | JSON v2, ask mode, `brew vulns`, tap trust via `trusted: true` |

| Platform | Support |
|----------|---------|
| macOS (Apple Silicon + Intel) | Full |
| Linux (x86_64 + ARM64) | Full |

---

## Security

- **`brew vulns`** — On-demand CVE scanning of the highlighted formula (press `v` in the TUI)
- **govulncheck** — Go dependency vulnerability scanning in CI
- **gosec** — Static security analysis in CI
- **Gated releases** — Tests + lint must pass before any release is published

Found a vulnerability? Report it via [GitHub Security Advisories](https://github.com/Valkyrie00/bold-brew/security/advisories).

---

## Contributing

We welcome contributions! See [CONTRIBUTING.md](CONTRIBUTING.md) for setup instructions, project structure, and guidelines.

Quick start:

```sh
git clone https://github.com/Valkyrie00/bold-brew.git && cd bold-brew
make build-local && make test quality-local
```

## Contributors

<a href="https://github.com/Valkyrie00/bold-brew/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=Valkyrie00/bold-brew" />
</a>

## License

MIT — see [LICENSE](LICENSE) for details.

---

<div align="center">
  <sub>Built with care for the Homebrew community</sub>
  <br><br>

  [![GitHub stars](https://img.shields.io/github/stars/Valkyrie00/bold-brew?style=social)](https://github.com/Valkyrie00/bold-brew/stargazers)
  [![GitHub forks](https://img.shields.io/github/forks/Valkyrie00/bold-brew?style=social)](https://github.com/Valkyrie00/bold-brew/network/members)

</div>
