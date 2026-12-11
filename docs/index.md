---
layout: home
title: ddalus
titleTemplate: Fingerprint manager for Linux
hero:
  name: ddalus
  text: Your fingerprint, everywhere you type a password
  tagline: A desktop-agnostic fingerprint manager for Linux. Enroll with an animated, step-by-step guide and choose where your finger unlocks things. Works the same on GNOME, KDE, niri, sway, Hyprland and the rest.
  image:
    light: /brand/hero-light.svg
    dark: /brand/hero-dark.svg
    alt: ''
  actions:
    - theme: brand
      text: Install
      link: /install
    - theme: alt
      text: How it works
      link: /how-it-works
    - theme: alt
      text: GitHub
      link: https://github.com/nathabonfim59/ddalus
features:
  - title: Enroll by touch
    details: Pick any of your ten fingers on a drawing of your hands. The ridges of the mark light up with every accepted touch, and you can test, re-enroll or delete each finger.
    link: /guide/fingerprints
  - title: sudo, lock screens, polkit
    details: Turn the fingerprint on or off for sudo, swaylock, gtklock, waylock, i3lock and admin prompts. You see the exact change first, and the old file is backed up.
    link: /guide/system
  - title: 1Password
    details: Unlock your vault with a touch. A live checklist shows what is missing, "Set up for me" fixes what it can, and a guide covers the rest.
    link: /guide/1password
  - title: SSH keys
    details: Approve SSH key use with your fingerprint through the 1Password SSH agent, plus a read-only hardening checklist for your SSH server.
    link: /guide/ssh
  - title: Never runs as root
    details: The app talks to fprintd over D-Bus. PAM edits go through a tiny helper started with pkexec that takes only an allowlisted service name, never a path.
    link: /how-it-works
  - title: Your password still works
    details: The fingerprint is always added in front of your password, never instead of it. The login screen stays password-only, so your keyring still unlocks.
    link: /how-it-works#the-password-always-works
---

<div class="dd-shots vp-doc">

## See it

<div class="grid">
<figure>
  <img src="./screenshots/01-fingers.png" alt="The Fingerprints page: a drawing of both hands with one finger enrolled">
  <figcaption>Pick a finger on your hands.</figcaption>
</figure>
<figure>
  <img src="./screenshots/02-enroll-progress.png" alt="Enrolling: the fingerprint mark with four of nine ridges lit and the text Touch 4 of 9">
  <figcaption>Each touch lights up a ridge.</figcaption>
</figure>
<figure>
  <img src="./screenshots/05-test.png" alt="The Test sensor page">
  <figcaption>Test the sensor any time.</figcaption>
</figure>
</div>

</div>
