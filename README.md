# psst

*Psst. Found a few openings.*

Psst brings software engineering internship opportunities to your terminal. Pick a profile, get a short list, and open the leads you want to apply to.

> [!IMPORTANT]
> Before the first public release, build locally. The user reports standalone macOS and Linux checks complete, but upstream reuse permission is not independently established; see [release checks](docs/release-checks.md). Releases contain executables, not source listings.

## Run

Requires Go 1.25+ and macOS or Linux (including WSL). Native Windows is unsupported.

From a checkout:

```sh
go build -o psst ./cmd/psst
./psst
```

Internet access is needed to fetch listings. If a refresh fails, Psst can use a previously validated cached dataset and shows its download time.

## Install a release

When a [GitHub Release](https://github.com/simonteague6/psst/releases) is available, download `psst_vX.Y.Z_darwin_arm64` or `psst_vX.Y.Z_darwin_amd64` for macOS, or `psst_vX.Y.Z_linux_arm64` or `psst_vX.Y.Z_linux_amd64` for Linux. Download `SHA256SUMS` from the same release and check it in the download directory:

```sh
binary=psst_vX.Y.Z_linux_amd64 # substitute your actual downloaded filename
awk -v name="$binary" '$2 == name' SHA256SUMS | shasum -a 256 -c
chmod +x "$binary"
./"$binary" --version
```

If you download all four binaries, run `shasum -a 256 -c SHA256SUMS` directly (or `sha256sum -c SHA256SUMS` on Linux). Move the executable to a directory on your `PATH` if desired. Psst downloads listings at runtime; an internet connection is needed for the first refresh. Release maintainers: see [release process](docs/release-process.md).

## Get your leads

1. Launch Psst to create `~/.config/psst/profiles.toml` (or `$XDG_CONFIG_HOME/psst/profiles.toml`). The profile screen shows the actual path.
2. Edit the file to set your seasons, locations, and opportunity age limit. Restart to apply changes. Omit `seasons` or set `seasons = []` to include any season, including year-round listings. When specified, season names must match the source, such as `Summer 2027`.
3. Select a profile and enter how many opportunities you want. Profile choices use compact, equal-width blocks; the configuration path appears below them.

Psst uses a fullscreen charcoal interface. Each opportunity appears in its own background block, with the role, company, location, season, and source-added date. The selected block has a lighter background. Each opportunity has a full-height left strip: gray by default, green when marked applied, and red when dismissed. Applied and dismissed labels occupy the top padding row, including in history, so changing status does not move the card's contents. Application URLs stay hidden; press `o` to open the selected opportunity.

Psst shows matching open opportunities, newest source-added date first. It keeps your profile's filters even when fewer matches are available. The layout adapts to terminal size; use `PgUp` / `PgDn` (or `Ctrl-U` / `Ctrl-D`) to scroll through details in smaller terminals.

| Key | Action |
| --- | --- |
| `j` / `k`, arrows | Navigate |
| `o` | Open application link |
| `a` / `d` | Mark applied / dismiss |
| `u` | Undo a decision |
| `m` | Show more without repeats in this run |
| `h` | View applied and dismissed opportunities |
| `PgUp` / `PgDn`, `Ctrl-U` / `Ctrl-D` | Scroll details |
| `?` | Toggle the keybindings panel on any screen |
| `Esc` | Close help or return from history |
| `q` / `Ctrl-C` | Quit and restore the terminal |

Opening a link does not mark an opportunity applied. Decisions stay on your computer and persist across runs and profiles. Psst does not submit applications.

## Where the leads come from

Listings come from the public [SimplifyJobs/Pitt CSC Summer 2027 feed](https://github.com/SimplifyJobs/Summer2027-Internships).

Check eligibility on the employer's application page. Remote labels do not establish US eligibility. Coverage is incomplete, and **Added to source** is not the employer's publication date.

## Checks

Pull requests run formatting, dependency, vet, test, and build checks through [GitHub Actions](.github/workflows/checks.yml). Review requirements are in [CODING_STANDARDS.md](CODING_STANDARDS.md).
