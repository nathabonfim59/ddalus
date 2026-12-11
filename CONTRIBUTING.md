# Contributing

Thanks for helping. Bug reports, reader compatibility notes and pull requests are all welcome.

## Before you start

For anything bigger than a small fix, open an issue first so we can agree on the approach.

## Development

```sh
make            # build both binaries into build/
make test       # go vet and race-enabled tests
build/ddalus --demo   # the whole UI with a simulated sensor
```

See [Development](https://nathabonfim59.github.io/ddalus/development) for the repository layout,
and `npm ci && npm run docs:dev` to work on the docs.

## Pull requests

- Keep `make test` green. New behaviour in `internal/pamconf`, `internal/helper` and
  `internal/checks` needs tests.
- Changes to the helper or to PAM editing get extra scrutiny: keep the helper small, keep its input
  an allowlisted service name, and never widen what it can write.
- If the UI changes, run `make shots` and commit the updated screenshots.
- Update the docs in `docs/` when user-visible behaviour changes.

By contributing you agree that your contribution is licensed under the [MIT License](LICENSE).
