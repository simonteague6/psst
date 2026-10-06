# Release checks (issue #7)

This is a build and verification procedure, **not a published release**. Use a SemVer tag such as `v1.0.0` only after review; use Conventional Commit messages and `feat/issue-N` branches, and a Conventional PR title if a PR is later opened. Do not publish binaries, tag, or announce availability until the gates below pass.

## Automated checks

From the repository root run `go test ./...`, `go vet ./...`, and `go test -race ./...` where supported. `go test ./cmd/psst -run TestReleaseBuildsVersionedStandaloneExecutables -count=1` builds macOS arm64/amd64 and Linux arm64/amd64 with CGO disabled; it checks executable output, ELF magic on Linux, and runs `--version` for the host binary. `sh scripts/build-release.sh v1.0.0 ./dist` produces four standalone binaries, with no source listings included. `file ./dist/*` checks their platform architecture; check each binary's version on its target OS before publication. Builds are not a substitute for platform terminal checks.

## Manual terminal smoke gate — partially verified

On **both macOS and Linux** (WSL may use Linux build), in a terminal with an isolated home/config/cache root, run the matching binary and verify:

1. First launch creates and displays the configuration path; profile selection navigates and Enter confirms; edit TOML and restart to verify it is preserved.
2. Enter a positive count and navigate a shortlist; open a real application link and verify browser behavior without changing status. Check a browser failure is visible.
3. Mark applied and dismissed, undo in the shortlist and in history after a restart, and check exclusions; request show more and verify no same-run repeats.
4. Resize the terminal at profile, shortlist, and history screens; verify usable rendering, visible instructions and error/warning text; quit cleanly with `q`.
5. Disconnect the network after a successful refresh and relaunch: verify cached warning and download time; with no cache, verify the refresh error.

Live network listings and browser actions are deliberately excluded from automated tests. No Linux terminal or browser integration smoke result is claimed here; cross-compilation only verifies the build. Simon reports successful macOS terminal testing with `go run ./cmd/psst`: normal online discovery, an actionable error with no results when offline without `listings.json`, and cached fallback with the download timestamp when offline with a populated cache. These are user-reported source-run checks, not standalone-binary or full-scenario validation. Remaining macOS scenarios and Linux terminal checks are still pending. Record actual terminal, OS/architecture, date, and pass/fail observations when these are performed.

## Upstream access/reuse gate — unresolved

On 2026-10-06, `https://github.com/SimplifyJobs/Summer2027-Internships` responded HTTP 200; GitHub's repository API (`https://api.github.com/repos/SimplifyJobs/Summer2027-Internships`) reported `default_branch: dev` and `license: null`. `https://api.github.com/repos/SimplifyJobs/Summer2027-Internships/license` returned HTTP 404. The `dev` root contents API listed `.github`, `.gitignore`, `CONTRIBUTING.md`, `README-Inactive.md`, `README-Off-Season.md`, `README.md`, `archived`, `list_updater`, `main.py`, `pyproject.toml`, and `uv.lock`, but no root license file. These observations do **not** confer redistribution permission. Before public distribution, recheck the upstream terms and access and obtain appropriate permission/legal review for the intended use. The build includes no feed data; user devices download the live structured feed on demand. Do not package a scraped or downloaded dataset, and do not call the public release ready while permission or manual platform validation remains unresolved.
