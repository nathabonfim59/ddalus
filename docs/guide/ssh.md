# SSH & security

## Approve SSH keys with your fingerprint

Keep your SSH keys in 1Password and every `ssh` or `git` use asks for your fingerprint, with no
private keys on disk. ddalus checks that:

- 1Password is installed;
- its SSH agent is on (`~/.1password/agent.sock` exists; turn it on in 1Password under
  **Settings > Developer**);
- `~/.ssh/config` points to it.

On the **SSH & Security** page, **Set up for me** backs up `~/.ssh/config` and adds this to the top:

```
Host *
    IdentityAgent ~/.1password/agent.sock
```

Then test it with `ssh -T git@github.com`. If you manage your dotfiles (chezmoi, stow and so on),
add those lines to your dotfiles source instead.

## Remote sudo stays password-only

Over SSH, `sudo` always asks for your password. You are not at the computer, so a fingerprint
prompt would only wait for a touch that cannot happen.

## SSH server hardening

If an SSH server is installed, ddalus reads `/etc/ssh/sshd_config` and shows whether password,
keyboard-interactive and root password logins are allowed. This check is **read-only**: ddalus
never edits `sshd_config`, so it cannot lock you out.

To turn them off, first make sure key-based login works, then create
`/etc/ssh/sshd_config.d/10-hardening.conf`:

```
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
```

Validate and reload:

```sh
sudo sshd -t && sudo systemctl reload sshd
```

If you never log in to this computer remotely, turn the server off instead:
`sudo systemctl disable --now sshd`.
