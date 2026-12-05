# Release checks

A release ships four standalone executables and a `SHA256SUMS` file, built from the release tag. No source dataset is included: each user downloads the listings feed at runtime from the upstream repository, so releases never redistribute listings.

Releases are automated. Release Please opens a release pull request from Conventional Commits on `main`; merging it builds the binaries, runs the checks, and publishes the result.

## Automated checks

From the repository root:

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test ./...
go build ./...
go test -race ./... # where supported
go test ./cmd/psst -run TestReleaseBuildsVersionedStandaloneExecutables -count=1
go test ./scripts -count=1
sh scripts/build-release.sh vX.Y.Z ./dist
```

The `cmd/psst` test checks the four cross-builds and the host `--version` output. The `scripts` test checks packaging and Release Please's configuration. From `dist`, verify the artifacts with `shasum -a 256 -c SHA256SUMS`, then remove the directory. Builds do not replace an actual terminal check.

## Terminal smoke checks

For each release, on both macOS and Linux, use a terminal with an isolated home, config, and cache root, and check:

1. First launch creates and shows the configuration path; profile selection navigates and Enter confirms; edited TOML survives a restart.
2. Enter a positive count, navigate the shortlist, and open a real application link; a browser failure is visible.
3. Mark applied and dismissed, undo in the shortlist and in history after a restart, and check exclusions; show more produces no same-run repeats.
4. Resize at the profile, shortlist, and history screens; rendering and warnings stay readable; quit with `q`.
5. Disconnect after a successful refresh and relaunch: the cached warning and download time show; with no cache, the refresh error shows.

The v0.3.0 standalone checks were run by the maintainer on macOS and Linux. Automated tests do not cover live network or browser behavior.

## Attribution

Psst is an independent client of the SimplifyJobs feed and is not affiliated with Simplify or the Pitt Computer Science Club. The feed's data belongs to its maintainers; do not package downloaded datasets into releases.
