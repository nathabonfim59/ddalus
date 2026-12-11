# Development

## Build

Requires Go (the version in `go.mod`), a C compiler and the X11, Wayland and OpenGL headers that
[Fyne](https://docs.fyne.io/started/) needs.

```sh
make            # build/ddalus and build/ddalus-helper
make test       # go vet and race-enabled tests
make shots      # screenshots into docs/screenshots, headless
make packages   # dist/: .pkg.tar.zst, .deb, .rpm (nfpm, pinned in tools/go.mod)
make appimage   # dist/ddalus-<version>-x86_64.AppImage (needs squashfs-tools)
```

Run `build/ddalus --demo` to work on the UI without a reader.

## Layout

| Path | What |
|---|---|
| `cmd/ddalus` | The app |
| `cmd/ddalus-helper` | The root helper, statically linked |
| `cmd/ddalus-shots` | Renders the screenshots with a simulated sensor |
| `internal/fprint` | fprintd over D-Bus, and a fake device for the demo and tests |
| `internal/pamconf` | Pure PAM file parsing and editing |
| `internal/helper` | The helper's I/O: allowlist, backups, atomic writes |
| `internal/helperapi` | The contract between app and helper |
| `internal/checks` | Read-only system checks: lock screens, polkit agents, 1Password, sshd |
| `internal/ui` | The Fyne UI |
| `packaging` | nfpm, AppImage, desktop file, polkit policy, icon |
| `design/logo` | The logo generator (`logo.py`) and the site's brand files (`site.py`) |
| `docs` | This site (VitePress) |

## Docs

```sh
npm ci
npm run docs:dev
```

The site is published to GitHub Pages from `main` by `.github/workflows/docs.yml`. The brand files
in `docs/public` come from `design/logo/site.py`.

## Releases

Push a tag like `v0.3.0`. The release workflow builds the packages and the AppImage and attaches
them, with `SHA256SUMS`, to a GitHub release.
