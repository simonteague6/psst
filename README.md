# Psst

Fresh internship leads. Pick a few. Go apply. Psst is a small, local terminal discovery app with a mole's ear to the ground—not an application tracker.

> [!IMPORTANT]
> This project has **no verified public release yet**. Build locally with Go 1.24+; do not distribute source listings or claim a public release until the permission and terminal smoke gates in [release checks](docs/release-checks.md) are cleared.

## Install and run

On macOS (Apple Silicon or Intel) or Linux (including WSL), from a checkout:

```sh
go build -o psst ./cmd/psst
./psst --version
./psst
```

To build versioned standalone executables for macOS arm64/amd64 and Linux arm64/amd64 without requiring Go on the destination computer, run `sh scripts/build-release.sh v1.0.0 ./dist` from a checkout. The resulting `psst_v1.0.0_<os>_<arch>` binaries are not published releases; pick the file matching your OS and CPU, copy it to a directory on your `PATH` as `psst`, and run `psst`. WSL uses Linux; native Windows is unsupported. Run `psst --version` to see the embedded version (`dev` for an ordinary local build). The executable fetches the dataset on launch; internet access or a previously validated local cache is needed.

## A discovery run

On first launch Psst creates a commented TOML example at `$XDG_CONFIG_HOME/psst/profiles.toml`, or `~/.config/psst/profiles.toml` if `XDG_CONFIG_HOME` is unset. The profile-selection screen shows the resolved path; existing configuration is preserved. Edit this file in a text editor and restart to apply changes. Its examples select California in-person (no age limit), other recognized in-person locations outside California (seven-day source-added age limit), and source-designated remote (no age limit). Each starts with `Summer 2027`; add exact source terms such as `Fall 2027`, `Spring 2027`, or `Winter 2027` to `seasons` when those terms are available in the dataset. Remote labels do not establish US eligibility, and unknown geography is not assumed to match.

Select **one profile** using `j`/`k` or arrow keys and Enter; type a positive requested count and Enter. Psst refreshes once at launch and shows matching open, visible SWE opportunities newest first. A smaller shortlist or no matches does not relax your profile. Each listing shows company, role, locations, source term, application link, and **Added to source** date: this is not the employer's publication date.

On the shortlist, `j`/`k` or arrows navigate, `o` opens the application link, `a` explicitly marks applied, `d` dismisses, and `u` undoes a decision on the selected opportunity. Opening or viewing a listing never marks it applied. `m` shows another batch using your original count without repeating opportunities shown in this run; marking one does not replace it in the current batch. `h` reviews applied/dismissed opportunities across profiles and restarts, where `u` undoes a selected decision; Esc or `h` returns. `?` shows help; `q` exits. Decisions are stored locally, not submitted to employers.

If refresh fails, a usable cached dataset is shown with a warning and its **download time**, distinct from listing source-added dates. Without usable data Psst reports an actionable error. The cache defaults to `$XDG_CACHE_HOME/psst/listings.json` or `~/.cache/psst/listings.json`; decisions are in `decisions.json` beside the configuration. Psst has no account, server, background process, or automatic application tracking.

## Source and limits

Psst fetches the [SimplifyJobs/Pitt CSC Summer 2027 structured feed](https://github.com/SimplifyJobs/Summer2027-Internships) on demand. It does not bundle listings, scrape descriptions, or infer graduation year, class year, eligibility, or application likelihood. Check qualifications at each employer application page. Source coverage is not comprehensive, does not guarantee same-day discovery, and a source-added date is not an employer posting date. [Release checks](docs/release-checks.md) record the permission and platform-validation gates.
