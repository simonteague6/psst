# psst

*Psst. Found a few openings.*

Psst brings software engineering internship openings to your terminal. Pick a profile, get a shortlist, and open the ones you want to apply to.

## Install

Go 1.25 or newer, on macOS or Linux (including WSL). Native Windows is not supported.

```sh
go install github.com/simonteague6/psst/cmd/psst@latest
```

This puts a `psst` binary in your Go bin directory, usually `~/go/bin`. Make sure that directory is on your `PATH`.

Prefer a plain binary? Download one from [GitHub Releases](https://github.com/simonteague6/psst/releases) (`psst_vX.Y.Z_darwin_arm64`, `psst_vX.Y.Z_darwin_amd64`, `psst_vX.Y.Z_linux_arm64`, or `psst_vX.Y.Z_linux_amd64`), along with `SHA256SUMS` from the same release. Then check it and run:

```sh
binary=psst_vX.Y.Z_linux_amd64 # substitute your actual downloaded filename
awk -v name="$binary" '$2 == name' SHA256SUMS | shasum -a 256 -c
chmod +x "$binary"
./"$binary" --version
```

On Linux without `shasum`, replace it with `sha256sum -c`.

## Get your leads

1. Run `psst`. The first launch creates `~/.config/psst/profiles.toml` (or `$XDG_CONFIG_HOME/psst/profiles.toml`) and shows the path.
2. Edit the file to set your seasons, locations, and how old an opportunity may be. Season names must match the source, like `Summer 2027`.
3. Restart, pick a profile, and enter how many opportunities you want.

Psst shows matching open opportunities, newest first, in a fullscreen charcoal interface. Application links stay hidden until you open one, so you choose from the role, company, location, season, and date. Every decision is stored on your computer and survives restarts: `a` marks an opportunity applied, `d` dismisses it, `u` undoes either.

The first run needs internet to download listings. If a later refresh fails, Psst falls back to the last dataset it downloaded and shows when it was fetched.

| Key | Action |
| --- | --- |
| `j` / `k`, arrows | Navigate |
| `o` | Open application link |
| `a` / `d` | Mark applied / dismiss |
| `u` | Undo a decision |
| `m` | Show more, without repeats in this run |
| `h` | View applied and dismissed opportunities |
| `PgUp` / `PgDn`, `Ctrl-U` / `Ctrl-D` | Scroll details in small terminals |
| `?` | Toggle the keybindings panel on any screen |
| `q` / `Ctrl-C` | Quit and restore the terminal |

## Where the leads come from

Listings come from the public [SimplifyJobs Summer 2027 feed](https://github.com/SimplifyJobs/Summer2027-Internships), maintained by Simplify and the Pitt Computer Science Club. Psst is an independent client: it downloads the feed on your machine when it refreshes and bundles no data in its releases. It is not affiliated with either project.

Read the posting before you apply. A remote label does not establish US eligibility, coverage is incomplete, and the date Psst shows is when a listing was added to the feed, not when the employer published it.

## Build from source

```sh
git clone https://github.com/simonteague6/psst.git
cd psst
go build -o psst ./cmd/psst
./psst
```

Contributions are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md). Psst is [MIT licensed](LICENSE). The listings feed belongs to its maintainers.
