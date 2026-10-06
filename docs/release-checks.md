# Release checks

The release pipeline builds four standalone executables and checksums from the release tag, with no source dataset bundled. See [release process](release-process.md) for automatic publishing and retry instructions. Before any release is available, build locally.

## Automated checks

From the repository root run `gofmt -l .` (no output), `go mod tidy -diff`, `go vet ./...`, `go test ./...`, `go build ./...`, and `go test -race ./...` where supported. `go test ./cmd/psst -run TestReleaseBuildsVersionedStandaloneExecutables -count=1` checks the four cross-builds and the host `--version` result. `go test ./scripts -count=1` checks packaging and Release Please's initial configuration. `sh scripts/build-release.sh v0.1.0 ./dist` builds versioned binaries and `SHA256SUMS`; from `dist`, run `shasum -a 256 -c SHA256SUMS`. Builds do not substitute for actual platform terminal checks.

## Terminal smoke checks

For both macOS and Linux standalone binaries (WSL may use the Linux binary), use a terminal with an isolated home/config/cache root and verify:

1. First launch creates and displays the configuration path; profile selection navigates and Enter confirms; edit TOML and restart to check preservation.
2. Enter a positive count and navigate a shortlist; open a real application link and check browser behavior without changing status. Check that a browser failure is visible.
3. Mark applied and dismissed, undo in the shortlist and in history after a restart, and check exclusions; request show more and check no same-run repeats.
4. Resize at profile, shortlist, and history screens; check rendering and warnings; quit with `q`.
5. Disconnect after a successful refresh and relaunch: check cached warning and download time; with no cache, check the refresh error.

Live network and browser actions are excluded from automated tests. In issue #9 the user checked the macOS and Linux standalone smoke checklists as complete. Those are user-reported outcomes; this document does not independently establish dates, terminal details, architecture, or individual scenario observations. Earlier macOS source-run checks with `go run ./cmd/psst` reported online discovery, an offline/no-cache error, and offline/cached fallback with the download timestamp.

## Upstream access and reuse

The user authorizes public publishing. The research report at `/Users/simonteague/Documents/research/psst/research-upstream-access-reuse-permission-2026-10-06.md` did not independently find explicit permission for the intended upstream reuse. On 2026-10-06, the public SimplifyJobs/Summer2027-Internships repository and its `dev` branch were accessible, but GitHub's license API returned HTTP 404 and the repository API reported `license: null`. Public visibility does not imply an open-source license or blanket permission. Psst acts as an independent client of the live structured feed; a release does not redistribute source listings. Recheck upstream terms and obtain appropriate permission/legal review for the intended use separately from permission to publish the Psst executable; do not package scraped or downloaded datasets.
