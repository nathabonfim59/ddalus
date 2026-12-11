# How it works

ddalus is two programs: the app, which runs as you, and `ddalus-helper`, a small program that
runs as root for a moment to change one PAM file.

## Talking to the sensor

The app talks to **fprintd** over D-Bus, in pure Go ([godbus](https://github.com/godbus/dbus)).
It does not link libfprint and carries no vendor drivers: whatever reader fprintd supports,
ddalus supports. Enrolled fingerprints are stored by fprintd, not by ddalus.

## The app never runs as root

Enrolling, testing and deleting your own fingerprints need no special rights. Only turning the
fingerprint on or off for a [PAM service](./guide/system) does, because those files belong to
root. For that, the app starts the helper with `pkexec`, and polkit asks for your password first.

## Changing PAM files

The helper is deliberately small and paranoid:

- Its only input is an action (`enable`, `disable`, `check`) and a service name from a fixed
  allowlist: `sudo`, `polkit-1`, `swaylock`, `gtklock`, `waylock`, `i3lock`. It never takes a path.
- Files are opened with `O_NOFOLLOW` and must be regular files: symlinks are refused.
- Files that are larger than 64 KiB, contain NUL bytes or use line continuations are refused and
  left for a human.
- Enabling inserts exactly two lines (a comment and the `auth sufficient pam_fprintd.so` rule)
  directly before the first `auth` rule. Disabling removes every `pam_fprintd` auth rule and
  ddalus's comments, and nothing else.
- Every change is backed up first to `/var/lib/ddalus/backups` (root-only, files mode 0600).
- The new file is written to a temporary file in the same directory, synced to disk, renamed over
  the old one in one step, then read back and checked.

The file transformations live in `internal/pamconf`, which does no I/O, so every case is covered
by unit tests.

## The sealed helper

Installed from a package, the helper is `/usr/lib/ddalus/ddalus-helper`, owned by root, and the
polkit policy names that exact path.

From an AppImage or a development build, the helper is a file you own. Running such a file as
root would let any program running as you swap it between the moment it is checked and the
moment it runs. So ddalus loads it into a **sealed memfd**, an in-memory file that can no longer
be changed once sealed, and runs that copy instead.

## The password always works

The fingerprint rule is `sufficient` and sits in front of your existing password rules, which
ddalus never touches. If the finger does not match, the reader is missing or fprintd is down, PAM
falls through to the password as before.

The login screen stays password-only: at login your password also unlocks your keyring, which a
fingerprint cannot do.

## Undoing everything

Press **Turn off** on every service in ddalus, or remove the two lines that start with
`# Added by ddalus` from the files in `/etc/pam.d`. Earlier versions of each file are in
`/var/lib/ddalus/backups`.
