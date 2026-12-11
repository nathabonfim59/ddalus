<img src="packaging/icons/io.github.nathabonfim59.ddalus.svg" width="96" alt="ddalus logo: an arch with a smaller arch inside and a line walking in through a door in the floor">

# ddalus

[![CI](https://github.com/nathabonfim59/ddalus/actions/workflows/ci.yml/badge.svg)](https://github.com/nathabonfim59/ddalus/actions/workflows/ci.yml)
[![Docs](https://img.shields.io/badge/docs-nathabonfim59.github.io%2Fddalus-7fc8ff)](https://nathabonfim59.github.io/ddalus/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A desktop-agnostic fingerprint manager for Linux. Enroll fingerprints with
an animated, step-by-step guide and choose where they unlock: sudo, your
lock screen, polkit admin prompts and 1Password. It works the same on
GNOME, KDE, niri, sway, Hyprland and others.

*Named after Daedalus, builder of the labyrinth: a fingerprint is a little
labyrinth of ridges.*

| Fingerprints | Enrolling | Done |
|---|---|---|
| ![](docs/screenshots/01-fingers.png) | ![](docs/screenshots/02-enroll-progress.png) | ![](docs/screenshots/04-enroll-done.png) |

| Test | About |
|---|---|
| ![](docs/screenshots/05-test.png) | ![](docs/screenshots/09-about.png) |

## What it does

- **Fingerprints**: pick any of your ten fingers on a drawing of your hands,
  enroll it (the ridges light up with every accepted touch), test, re-enroll
  or delete it.
- **Where it works**: turn fingerprint on or off for sudo, swaylock/gtklock/waylock/
  i3lock and polkit admin prompts. You see the exact change before it is
  made, and the old file is backed up. Starts a polkit agent if your
  compositor has none.
- **1Password**: system unlock, with a live checklist, "Set up for me" and a
  troubleshooting guide. Bitwarden is coming soon.
- **SSH & Security**: approve SSH key use with your fingerprint (1Password SSH
  agent) and a read-only SSH server hardening checklist.

Your password always keeps working as a fallback. The login screen stays
password-only so your keyring still unlocks at login.

## Install

Packages for Arch, Debian/Ubuntu and Fedora, and an AppImage, are on the
[releases page](https://github.com/nathabonfim59/ddalus/releases). See the
[install guide](https://nathabonfim59.github.io/ddalus/install) for details.

**Documentation: <https://nathabonfim59.github.io/ddalus/>**

## How it works

- Talks to **fprintd** over D-Bus in pure Go (godbus). No libfprint linking,
  no vendor blobs.
- The app never runs as root. PAM changes go through `ddalus-helper`, a
  small static binary started with `pkexec`. It accepts only an allowlisted
  service name (never a path), refuses symlinks, backs files up to
  `/var/lib/ddalus/backups`, writes atomically and re-verifies the result.
- When the helper is not the root-owned system copy (AppImage, development
  builds), ddalus loads it into a **sealed memfd** and runs that, so no
  process can swap the binary between loading and execution as root.

## Build

Requires Go 1.24+, a C compiler and the usual X11/Wayland/GL headers (Fyne).

```sh
make            # build/ddalus and build/ddalus-helper
make test       # vet + race-enabled tests
make shots      # headless screenshots (no display needed)
make packages   # dist/: .pkg.tar.zst, .deb, .rpm (nfpm, pinned in tools/go.mod)
make appimage   # dist/ddalus-<version>-x86_64.AppImage (needs squashfs-tools)
```

Try the UI without touching your sensor: `ddalus --demo`.
Check that admin access works: `ddalus --check-helper` (changes nothing).

The GUI binary needs glibc 2.38 or newer (Ubuntu 24.04+, Debian 13+,
Fedora 39+, Arch). The helper is statically linked.

Contributions are welcome: see [CONTRIBUTING.md](CONTRIBUTING.md). Report
security issues privately: see [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE)
