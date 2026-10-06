package psst

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Profile is a named, editable set of discovery preferences.
// Empty include_locations means any recognized in-person geography when remote is false.
type Profile struct {
	Name             string   `toml:"name"`
	Seasons          []string `toml:"seasons"`
	IncludeLocations []string `toml:"include_locations"`
	ExcludeLocations []string `toml:"exclude_locations"`
	Remote           bool     `toml:"remote"`
	MaxAgeDays       *int     `toml:"max_age_days"`
}
type profileFile struct {
	Profiles []Profile `toml:"profiles"`
}

const exampleProfiles = `# Edit this file with a text editor, then restart Psst.
# Terms are exact source terms, e.g. "Fall 2027", "Spring 2027", "Winter 2027".
# Remote is source-designated only: "Remote" does not guarantee US eligibility.
# An empty include_locations selects recognized in-person locations outside exclusions.
# Each advertised location is evaluated separately; unknown geography is not assumed to match.
[[profiles]]
name = "California in-person"
seasons = ["Summer 2027"]
include_locations = ["California"]

[[profiles]]
name = "Other in-person"
seasons = ["Summer 2027"]
exclude_locations = ["California"]
max_age_days = 7

[[profiles]]
name = "Remote"
seasons = ["Summer 2027"]
remote = true
`

func configPath() (string, error) {
	root := os.Getenv("XDG_CONFIG_HOME")
	if root == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		root = filepath.Join(home, ".config")
	}
	return filepath.Join(root, "psst", "profiles.toml"), nil
}
func loadProfiles() (string, []Profile, bool, error) {
	path, err := configPath()
	if err != nil {
		return "", nil, false, err
	}
	created := false
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return path, nil, false, err
		}
		file, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(e, os.ErrExist) {
			data, err = os.ReadFile(path)
		} else if e != nil {
			return path, nil, false, e
		} else {
			_, e = file.WriteString(exampleProfiles)
			closeErr := file.Close()
			if e == nil {
				e = closeErr
			}
			if e != nil {
				return path, nil, false, e
			}
			data = []byte(exampleProfiles)
			created = true
			err = nil
		}
	}
	if err != nil {
		return path, nil, false, err
	}
	var cfg profileFile
	md, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return path, nil, created, err
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return path, nil, created, fmt.Errorf("unknown setting %s", undecoded[0])
	}
	if len(cfg.Profiles) == 0 {
		return path, nil, created, errors.New("add at least one [[profiles]] entry")
	}
	seen := map[string]bool{}
	for _, p := range cfg.Profiles {
		if strings.TrimSpace(p.Name) == "" || seen[p.Name] {
			return path, nil, created, fmt.Errorf("profile names must be nonempty and unique: %q", p.Name)
		}
		seen[p.Name] = true
		if len(p.Seasons) == 0 {
			return path, nil, created, fmt.Errorf("profile %q: set at least one source season", p.Name)
		}
		for _, term := range p.Seasons {
			if strings.TrimSpace(term) == "" {
				return path, nil, created, fmt.Errorf("profile %q: empty season", p.Name)
			}
		}
		if p.MaxAgeDays != nil && *p.MaxAgeDays < 0 {
			return path, nil, created, fmt.Errorf("profile %q: max_age_days must be nonnegative", p.Name)
		}
		if p.Remote && (len(p.IncludeLocations) > 0 || len(p.ExcludeLocations) > 0) {
			return path, nil, created, fmt.Errorf("profile %q: remote cannot combine with in-person location rules", p.Name)
		}
		for _, location := range append(append([]string{}, p.IncludeLocations...), p.ExcludeLocations...) {
			if strings.TrimSpace(location) == "" {
				return path, nil, created, fmt.Errorf("profile %q: empty location rule", p.Name)
			}
		}
	}
	return path, cfg.Profiles, created, nil
}

// Explicit remote labels and comma-delimited place names occur in the source.
// Match entire city/state tokens, never substrings (e.g. CA is not Canada).
func remoteLocation(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "remote" || strings.HasPrefix(v, "remote in ")
}

var states = map[string]string{
	"al": "alabama", "ak": "alaska", "az": "arizona", "ar": "arkansas", "ca": "california", "co": "colorado", "ct": "connecticut", "de": "delaware", "fl": "florida", "ga": "georgia", "hi": "hawaii", "id": "idaho", "il": "illinois", "in": "indiana", "ia": "iowa", "ks": "kansas", "ky": "kentucky", "la": "louisiana", "me": "maine", "md": "maryland", "ma": "massachusetts", "mi": "michigan", "mn": "minnesota", "ms": "mississippi", "mo": "missouri", "mt": "montana", "ne": "nebraska", "nv": "nevada", "nh": "new hampshire", "nj": "new jersey", "nm": "new mexico", "ny": "new york", "nc": "north carolina", "nd": "north dakota", "oh": "ohio", "ok": "oklahoma", "or": "oregon", "pa": "pennsylvania", "ri": "rhode island", "sc": "south carolina", "sd": "south dakota", "tn": "tennessee", "tx": "texas", "ut": "utah", "vt": "vermont", "va": "virginia", "wa": "washington", "wv": "west virginia", "wi": "wisconsin", "wy": "wyoming", "dc": "district of columbia",
}

func placeTokens(v string) []string {
	if remoteLocation(v) {
		return nil
	}
	parts := strings.Split(v, ",")
	tokens := make([]string, 0, len(parts)+1)
	recognized := false
	for i, part := range parts {
		part = strings.ToLower(strings.TrimSpace(part))
		if part == "" {
			continue
		}
		if full, ok := states[part]; ok {
			part = full
			recognized = true
		} else if i > 0 || len(parts) == 1 {
			for _, full := range states {
				if part == full {
					recognized = true
					break
				}
			}
			if part == "canada" || part == "uk" || part == "united kingdom" || part == "united states" {
				recognized = true
			}
		}
		tokens = append(tokens, part)
	}
	if !recognized {
		return nil
	}
	return tokens
}
func locationMatch(rule string, tokens []string) bool {
	parts := strings.Split(rule, ",")
	for _, part := range parts {
		part = strings.ToLower(strings.TrimSpace(part))
		if full, ok := states[part]; ok {
			part = full
		}
		found := false
		for _, token := range tokens {
			if token == part {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
func matchesProfile(p Profile, o Opportunity, now time.Time) bool {
	season := false
	for _, term := range p.Seasons {
		if contains(o.Seasons, term) {
			season = true
			break
		}
	}
	if !season {
		return false
	}
	if p.MaxAgeDays != nil && now.Sub(time.Unix(o.added, 0)) > time.Duration(*p.MaxAgeDays)*24*time.Hour {
		return false
	}
	for _, location := range o.Locations {
		if p.Remote {
			if remoteLocation(location) {
				return true
			}
			continue
		}
		tokens := placeTokens(location)
		if len(tokens) == 0 {
			continue
		}
		included := len(p.IncludeLocations) == 0
		for _, rule := range p.IncludeLocations {
			if locationMatch(rule, tokens) {
				included = true
			}
		}
		for _, rule := range p.ExcludeLocations {
			if locationMatch(rule, tokens) {
				included = false
			}
		}
		if included {
			return true
		}
	}
	return false
}
