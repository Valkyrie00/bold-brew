---
title: "Bold Brew v2.4: Multi-Select, Pinning, and Flathub in the Package List"
date: "2026-12-19"
description: "Bold Brew v2.4 adds multi-select with bulk install, update, and remove, package pinning, Flathub apps in the normal list on Linux, a this-OS-only filter, a fixed vulnerability scan, Brewfile improvements, and better readability on light terminals."
keywords: "Bold Brew 2.4, bbrew, multi-select, bulk install, brew pin, Flathub, Flatpak, this OS only, brew vulns, Brewfile, Homebrew TUI, package manager"
tags:
  - Homebrew
  - Flatpak
  - TUI
  - macOS
  - Linux
---

# Bold Brew v2.4: Multi-Select, Pinning, and Flathub in the Package List

**Bold Brew v2.4** is out. This release is about doing more with fewer keystrokes: select several packages and act on all of them at once, pin the ones you want to keep at their current version, and, on Linux, browse Flathub apps right next to your Homebrew packages. It also fixes the vulnerability scan, makes Brewfile mode faster and more reliable with third-party taps, and keeps the UI readable on light terminal themes.

## Multi-Select and Bulk Actions

Until now, every install, update, or removal worked on one package at a time. In v2.4:

- Press **`Space`** to select or unselect the highlighted package; the cursor moves to the next row, so you can select a run of packages by tapping `Space`
- A **`Selected: N`** counter shows how many packages are selected
- Press **`i`**, **`u`**, or **`r`** to install, update, or remove all of them, after a confirmation that lists their names
- The selection survives searching, filtering, and sorting, so you can pick packages from different searches
- Press **`Esc`** on the table to clear the selection

Confirmation dialogs now open with **Confirm** focused, so `Enter` goes ahead and `Esc` cancels.

## Pin and Unpin

Press **`t`** to pin or unpin the highlighted package (or the selected ones) with `brew pin`. A pinned package stays at its current version:

- It is shown as **`(pinned)`** next to its version
- Update (`u`) and remove (`r`) skip it and remind you to press `t` to unpin
- Pinning casks needs Homebrew 5.1.12 or later

## Homepage and Sorting

- Press **`h`** to open the highlighted package's homepage in your browser
- The list now **starts sorted by downloads**, so the most used packages come first, in the full list and in search results. A Brewfile, being a curated list, starts sorted by name
- Sorting (`s`) cycles **Downloads → Name → Type**
- When the list is re-sorted or refreshed, the cursor stays on the same package instead of jumping to another row

## Flathub Apps in the Normal List (Linux)

On Linux with Flatpak installed, you no longer need a Brewfile to manage Flatpaks. Bold Brew lists the **Flathub apps** in the normal package list, tagged `[P]` and shown with their app names, which search matches too.

- Press **`P`** to show only Flatpaks
- System-wide Flatpaks can now be removed and updated, not only user installs
- `flatpak` now runs detached from the terminal, so a polkit password prompt can no longer take over the TUI

## Show Only Packages for This OS

The Homebrew catalog includes many casks that only run on macOS, and some formulae that need a specific OS or CPU. Press **`p`** to hide the packages Homebrew marks as unsupported on your OS or CPU architecture, based on the casks' supported platforms and the formulae's requirements.

The toggle is off by default, and installed packages always stay visible, whatever Homebrew says about them.

## Vulnerability Scan Fix

Recent Homebrew versions changed the `brew vulns --json` output, and Bold Brew read the new format as "no vulnerabilities" for every formula. v2.4 reads the current format (and still accepts the old one), reports when `brew vulns` skipped a formula instead of calling it clean, and sorts the results by severity. As before, press **`v`** on a formula to scan it.

## Brewfile Improvements

- **Faster start:** the list appears right away, with placeholders for tap packages while their info loads
- **Full names:** tap packages listed by full name, such as `cask "ublue-os/tap/framework-tool"`, now resolve correctly, and install, update, and remove use the tap-qualified name, so a tap package that shares its name with a core one is never installed from core
- **Remote taps:** when a remote Brewfile (`bbrew -f https://...`) lists taps, Bold Brew asks before adding them. Only load Brewfiles you trust
- **Tap options:** like `brew bundle`, a tap line can give a clone URL and `trusted: true`, which trusts the tap after adding it (Homebrew 7 refuses to load formulae from untrusted taps). `homebrew/core` and `homebrew/cask` are built in and skipped
- **Mac App Store:** `mas` needs your password to install or remove apps, so Bold Brew suspends the TUI while it runs and you type it in the terminal
- **Export:** `e` now writes the taps of your tap formulae and casks and uses tap-qualified names, like `brew bundle dump`, and asks before overwriting an existing `~/Brewfile`

## Readable on Light Terminals

Warnings, headings, and shortcut keys used bright yellow, which is hard to read on a light background. Bold Brew now uses the terminal's standard ANSI yellow, so your terminal theme picks a readable shade. The help screen (`?`) is also sized to its content, and on short terminals you can scroll it with `↑/↓`, `j/k`, `PgUp/PgDn`, and `Home/End`.

## Upgrade

Update Bold Brew to v2.4 with:

```
brew upgrade bbrew
```

Or install fresh:

```
brew install bbrew
```

### Moving Off the Old Tap

Bold Brew is in `homebrew/core`, and the `valkyrie00/bbrew` tap is deprecated and no longer receives updates. If you installed with `brew install valkyrie00/bbrew/bbrew`, run `brew update` and Homebrew will migrate you to the core formula, or switch manually:

```
brew uninstall valkyrie00/bbrew/bbrew && brew untap valkyrie00/bbrew && brew install bbrew
```

See the [docs](/docs/) for the full list of keyboard shortcuts, and the [changelog](/changelog/) for every change in this release.

---

*Bold Brew is the official Homebrew TUI for Project Bluefin, Aurora, and Universal Blue. Used by tens of thousands of developers on macOS and Linux.*
