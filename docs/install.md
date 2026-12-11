# Install

ddalus needs **fprintd** (the fingerprint daemon) and its PAM module, plus **polkit** for the admin
prompt it shows before changing system files. The packages pull these in for you.

## Packages

Download the package for your distribution from the
[latest release](https://github.com/nathabonfim59/ddalus/releases/latest).

::: code-group

```sh [Arch]
sudo pacman -U ddalus-*-x86_64.pkg.tar.zst
```

```sh [Debian, Ubuntu]
sudo apt install ./ddalus_*_amd64.deb
```

```sh [Fedora]
sudo dnf install ./ddalus-*.x86_64.rpm
```

:::

Each package installs:

| Path | What |
|---|---|
| `/usr/bin/ddalus` | The app |
| `/usr/lib/ddalus/ddalus-helper` | The root helper, run only through `pkexec` |
| `/usr/share/polkit-1/actions/io.github.nathabonfim59.ddalus.policy` | Lets polkit ask for your password before the helper runs |
| `/usr/share/applications/io.github.nathabonfim59.ddalus.desktop` | The launcher entry |

## AppImage

For any other distribution, use the AppImage from the same release. Install fprintd and its PAM
module with your package manager first.

```sh
chmod +x ddalus-*-x86_64.AppImage
./ddalus-*-x86_64.AppImage
```

The AppImage carries its own helper. See [how it is run safely](./how-it-works#the-sealed-helper)
when it is not the root-owned system copy.

## Requirements

- Linux with a fingerprint reader supported by [libfprint](https://fprint.freedesktop.org/supported-devices.html).
- glibc 2.38 or newer for the app: Ubuntu 24.04+, Debian 13+, Fedora 39+, Arch. The helper is
  statically linked.
- fprintd and its PAM module: `fprintd` on Arch, `fprintd` and `libpam-fprintd` on Debian and
  Ubuntu, `fprintd` and `fprintd-pam` on Fedora.

## Check that it works

```sh
ddalus --check-helper   # asks for your password, then confirms admin access works; changes nothing
ddalus --demo           # the whole UI with a simulated sensor; never touches your reader
ddalus --version
```

## Build from source

See [Development](./development).
