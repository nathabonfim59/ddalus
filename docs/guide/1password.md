# 1Password

1Password's desktop app can unlock with *system authentication*: it asks polkit, and polkit asks
for your fingerprint. ddalus checks every part of that chain and fixes what it can.

## The checklist

The 1Password card on the **Where it works** page shows a live checklist:

- 1Password's polkit rule is installed (`/usr/share/polkit-1/actions/com.1password.1Password.policy`).
- An authentication agent is running. See [Admin prompts need an agent](./system#admin-prompts-need-an-agent).
- Admin prompts (polkit) accept your fingerprint.
- **Settings > Security > Unlock using system authentication** is on in 1Password.
- 1Password reports fingerprint unlock as ready.

## Set up for me

**Set up for me** starts an authentication agent (and adds it to autostart) and turns the
fingerprint on for admin prompts. Then finish in 1Password:

1. Open **Settings > Security** and turn **Unlock using system authentication** off, then on.
2. Press **Restart 1Password** in ddalus.
3. Unlock once with your account password, then lock (`Ctrl+Shift+L`) and touch the sensor.

## Still asking for a password?

1Password needs one password unlock after each start: the unlock secret is kept in memory and
cleared when it quits. That first password is expected.

If the lock screen still only shows a password field:

1. In 1Password, open **Settings > Security** and toggle **Unlock using system authentication**
   off, then on.
2. Quit 1Password completely (tray icon > Quit, or **Restart 1Password** in ddalus).
3. Start it, unlock once with your password, then lock with `Ctrl+Shift+L`.
4. Click the fingerprint icon if no prompt appears, then touch your sensor.

ddalus reads `~/.config/1Password/logs/1Password_rCURRENT.log` for `Sys auth status: Ready` to
tell you whether 1Password considers it ready.

## Bitwarden

Fingerprint unlock for the Bitwarden desktop app is planned.
