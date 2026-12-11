# Security

ddalus changes PAM configuration through a helper that runs as root, so security reports are
taken seriously.

## Reporting a vulnerability

Please report it privately through
[GitHub's private vulnerability reporting](https://github.com/nathabonfim59/ddalus/security/advisories/new),
not in a public issue. Include the version (`ddalus --version`), your distribution and the steps
to reproduce it.

You should get a reply within a week.

## Scope

Of particular interest:

- anything that makes `ddalus-helper` write outside the allowlisted files in `/etc/pam.d`, or
  write content other than the fingerprint rule;
- ways to swap or influence the helper between its check and its execution as root;
- PAM edits that lock a user out or bypass the password.

How the helper is built is described in [How it works](https://nathabonfim59.github.io/ddalus/how-it-works).
