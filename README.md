# psst

*Psst. Found a few openings.*

Psst brings software engineering internship opportunities to your terminal. Pick a profile, get a short list, and open the leads you want to apply to.

> [!IMPORTANT]
> No verified public release yet. Build locally. Permission and platform checks remain open; see [release checks](docs/release-checks.md) before distributing binaries or source listings.

## Run

Requires Go 1.25+ and macOS or Linux (including WSL). Native Windows is unsupported.

From a checkout:

```sh
go build -o psst ./cmd/psst
./psst
```

Internet access is needed to fetch listings. If a refresh fails, Psst can use a previously validated cached dataset and shows its download time.

## Get your leads

1. Launch Psst to create `~/.config/psst/profiles.toml` (or `$XDG_CONFIG_HOME/psst/profiles.toml`). The profile screen shows the actual path.
2. Edit the file to set your seasons, locations, and opportunity age limit. Restart to apply changes. Examples use `Summer 2027`; season names must match the source.
3. Select a profile and enter how many opportunities you want.

Psst uses a fullscreen charcoal interface. Each opportunity appears in its own background block, with the role, company, location, season, and source-added date. The selected block has a lighter background and a left marker. Application URLs stay hidden; press `o` to open the selected opportunity.

Psst shows matching open opportunities, newest source-added date first. It keeps your profile's filters even when fewer matches are available. The layout adapts to terminal size; use `PgUp` / `PgDn` (or `Ctrl-U` / `Ctrl-D`) to scroll through details and notices in smaller terminals.

| Key | Action |
| --- | --- |
| `j` / `k`, arrows | Navigate |
| `o` | Open application link |
| `a` / `d` | Mark applied / dismiss |
| `u` | Undo a decision |
| `m` | Show more without repeats in this run |
| `h` | View applied and dismissed opportunities |
| `PgUp` / `PgDn`, `Ctrl-U` / `Ctrl-D` | Scroll details and notices |
| `?` | Toggle help on any screen |
| `Esc` | Close help or return from history |
| `q` / `Ctrl-C` | Quit and restore the terminal |

Opening a link does not mark an opportunity applied. Decisions stay on your computer and persist across runs and profiles. Psst does not submit applications.

## Where the leads come from

Listings come from the public [SimplifyJobs/Pitt CSC Summer 2027 feed](https://github.com/SimplifyJobs/Summer2027-Internships).

Check eligibility on the employer's application page. Remote labels do not establish US eligibility. Coverage is incomplete, and **Added to source** is not the employer's publication date.

## Checks

Pull requests run formatting, dependency, vet, test, and build checks through [GitHub Actions](.github/workflows/checks.yml). Review requirements are in [CODING_STANDARDS.md](CODING_STANDARDS.md).
