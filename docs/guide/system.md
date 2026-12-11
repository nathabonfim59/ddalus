# sudo, lock screens, polkit

The **Where it works** page lists every place your fingerprint can unlock, each with a **Turn on**
or **Turn off** button.

| Service | Where it asks | Fingerprint timeout |
|---|---|---|
| `sudo` | `sudo` in a terminal | 10 s, then your password |
| `polkit-1` | Admin prompts: installing software, changing settings | 10 s, then your password |
| `swaylock` | swaylock lock screen | none |
| `gtklock` | gtklock lock screen | none |
| `waylock` | waylock lock screen | none |
| `i3lock` | i3lock lock screen | none |

These are the only files ddalus will ever change. Interactive prompts get a short timeout so the
password is never far away. Lock screens wait for the finger.

## What turning it on does

**Turn on** adds two lines to the service's file in `/etc/pam.d`, directly above the
first `auth` rule:

```
# Added by ddalus: fingerprint authentication. Remove this line and the next to undo.
auth       sufficient   pam_fprintd.so timeout=10
```

`sufficient` means a matching finger is enough, and if it does not match (or times out), PAM goes
on to the password rules below, which are not touched. **Turn off** removes the rule
and the comment, and nothing else.

Before anything is written, ddalus shows you the exact diff and asks for your password through
polkit. The previous file is saved to `/var/lib/ddalus/backups`. See
[How it works](../how-it-works#changing-pam-files) for every safeguard.

::: info Vendor files
Some distributions keep PAM files in `/usr/lib/pam.d` and leave `/etc/pam.d` empty. ddalus then
copies the vendor file to `/etc/pam.d` with the rule added, which overrides it. Turning it off
again removes the copy when it would be identical to the vendor file.
:::

## Lock screens

| Lock screen | How fingerprint works |
|---|---|
| swaylock, gtklock, waylock, i3lock | Through PAM: use **Turn on**. |
| hyprlock | Talks to fprintd itself. Add `auth { fingerprint:enabled = true }` to `~/.config/hypr/hyprlock.conf`. |
| GNOME | Built in: the lock screen uses the `gdm-fingerprint` service. |
| KDE Plasma | Built in: the lock screen uses the `kde-fingerprint` service. |

ddalus only shows the lock screens you have installed.

## Admin prompts need an agent

polkit asks for passwords through an *authentication agent*. GNOME, KDE Plasma and COSMIC ship
their own. On sway, niri, Hyprland and other compositors there is often none running, and admin
prompts silently fail.

ddalus detects this. If an agent is installed but not running, **Set up agent for me** starts it
and adds it to your autostart. It knows mate-polkit, polkit-gnome, polkit-kde-agent, lxqt-policykit,
hyprpolkitagent and soteria. If none is installed, install one with your package manager.

## The login screen stays password-only

ddalus never adds the fingerprint to your display manager's login. At login, your password also
unlocks your keyring (GNOME Keyring, KWallet); a fingerprint cannot, so your saved secrets would
stay locked.
