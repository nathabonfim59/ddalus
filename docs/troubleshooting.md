# Troubleshooting

## "No fingerprint sensor was found"

ddalus sees what fprintd sees. Check fprintd directly:

```sh
fprintd-list "$USER"
```

If that finds no device, your reader is not supported by libfprint, or fprintd is not installed.
See the [list of supported devices](https://fprint.freedesktop.org/supported-devices.html).

## "pam_fprintd is not installed yet"

The fingerprint PAM module comes in its own package on some distributions:

```sh
sudo apt install libpam-fprintd   # Debian, Ubuntu
sudo dnf install fprintd-pam      # Fedora
```

On Arch it is part of `fprintd`.

## Admin prompts never appear

You have no polkit authentication agent running. See
[Admin prompts need an agent](./guide/system#admin-prompts-need-an-agent).

To check that admin access works at all:

```sh
ddalus --check-helper
```

## sudo still asks for my password first

Some PAM files include other files (`auth include system-auth`) and ddalus puts its rule above
the first `auth` line. If your distribution's file has an unusual layout, open it in
`/etc/pam.d/sudo` and check that the `# Added by ddalus` lines come before any other `auth`
rule. If they do and it still fails, [open an issue](https://github.com/nathabonfim59/ddalus/issues)
with the file's contents.

## 1Password still asks for my password

See [Still asking for a password?](./guide/1password#still-asking-for-a-password).

## Restore a PAM file

Every file ddalus changed was saved first:

```sh
sudo ls -l /var/lib/ddalus/backups
```

Copy a backup over the file in `/etc/pam.d` to restore it.

## Try the UI without a reader

```sh
ddalus --demo
```

Uses a simulated sensor and never touches your reader or your system files.
