# Contributing

Thanks for wanting to help. Psst is a small Go program with a Bubble Tea TUI, so most changes are small too. Keep the vocabulary in [GLOSSARY.md](GLOSSARY.md), keep the code simple, and send a pull request.

## Set up

You need Go 1.25 or newer on macOS or Linux.

```sh
git clone https://github.com/simonteague6/psst.git
cd psst
go build -o psst ./cmd/psst
go test ./...
```

## Before you open a pull request

Run the review checks in [CODING_STANDARDS.md](CODING_STANDARDS.md) from the repository root. All of them must pass, and `gofmt` must print nothing. CI runs the same commands on every pull request, so anything failing here fails there too.

## Pull requests

Give the pull request a Conventional Commit title: `type: description`, or `type(scope): description` for a focused change, like `feat(tui): add a search field` or `fix: keep the cache after a bad refresh`. Allowed types are `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, and `revert`. A CI check rejects other titles.

For a breaking change, add `!` after the type and a `BREAKING CHANGE: explanation` footer at the end of the pull request description.

Pull requests are squash-merged, so your title becomes the commit on `main`. Releases are automated by Release Please: `feat` bumps the minor version, `fix` bumps the patch version, and `chore` does not propose a release. Maintainers verify each release with the checklist in [release checks](docs/release-checks.md).

## Bugs and ideas

Open a GitHub issue with what you ran, what you expected, and what happened instead.
