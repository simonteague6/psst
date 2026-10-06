package psst

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"time"

	"github.com/simonteague6/psst/source"
)

// Source fetches the structured dataset once per discovery run.
type Source interface {
	Fetch(context.Context) ([]byte, error)
}

type Opportunity struct {
	ID              string
	Company         string
	Role            string
	Locations       []string
	Seasons         []string
	SourceAddedDate string
	ApplicationURL  string
	added           int64
}

type Shortlist struct {
	Opportunities []Opportunity
	Message       string
	Warning       string
}

type Session struct {
	source        Source
	opportunities []Opportunity
	warning       string
	loaded        bool
	profiles      []Profile
	selected      Profile
	configPath    string
	createdConfig bool
	clock         func() time.Time
}

func NewSession(source Source) *Session { return &Session{source: source, clock: time.Now} }

func (s *Session) SetClock(clock func() time.Time) { s.clock = clock }
func (s *Session) ConfigPath() string              { return s.configPath }
func (s *Session) CreatedConfig() bool             { return s.createdConfig }
func (s *Session) Profiles() []string {
	names := make([]string, len(s.profiles))
	for i, p := range s.profiles {
		names[i] = p.Name
	}
	return names
}
func (s *Session) SelectProfile(name string) error {
	for _, p := range s.profiles {
		if p.Name == name {
			s.selected = p
			return nil
		}
	}
	return fmt.Errorf("unknown profile %q; select a configured profile", name)
}

func (s *Session) Load(ctx context.Context) error {
	s.loaded = false
	s.opportunities = nil
	s.warning = ""
	path, profiles, created, err := loadProfiles()
	s.configPath = path
	s.createdConfig = created
	if err != nil {
		return fmt.Errorf("configuration %s: %w; edit the file and retry", path, err)
	}
	s.profiles = profiles
	s.selected = profiles[0]
	data, err := s.source.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("refresh failed: %w; check your connection and retry", err)
	}
	records, err := source.Parse(data)
	if err != nil {
		return fmt.Errorf("refresh failed: invalid source JSON: %w", err)
	}
	if len(records) == 0 {
		return errors.New("refresh failed: source dataset is empty; retry later")
	}
	opportunities := make([]Opportunity, 0)
	invalid := 0
	ids := make(map[string]bool)
	for _, r := range records {
		if !r.Active || !r.Visible || (r.Category != "Software" && r.Category != "Software Engineering") {
			continue
		}
		u, e := url.Parse(r.URL)
		if r.ID == "" || r.Company == "" || r.Role == "" || r.DatePosted <= 0 || len(r.Locations) == 0 || e != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || ids[r.ID] {
			invalid++
			continue
		}
		ids[r.ID] = true
		opportunities = append(opportunities, Opportunity{ID: r.ID, Company: r.Company, Role: r.Role, Locations: r.Locations, Seasons: r.Terms, SourceAddedDate: time.Unix(r.DatePosted, 0).UTC().Format("2006-01-02"), ApplicationURL: r.URL, added: r.DatePosted})
	}
	sort.Slice(opportunities, func(i, j int) bool {
		if opportunities[i].added == opportunities[j].added {
			return opportunities[i].ID < opportunities[j].ID
		}
		return opportunities[i].added > opportunities[j].added
	})
	s.opportunities = opportunities
	s.loaded = true
	s.warning = ""
	if invalid > 0 {
		s.warning = fmt.Sprintf("Data quality: skipped %d matching record(s) with invalid identity, application link, or source-added date.", invalid)
	}
	return nil
}
func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

func (s *Session) Shortlist(count int) (Shortlist, error) {
	if count <= 0 {
		return Shortlist{}, errors.New("requested count must be a positive number")
	}
	if !s.loaded {
		return Shortlist{}, errors.New("no source dataset available; refresh and retry")
	}
	matches := make([]Opportunity, 0)
	for _, o := range s.opportunities {
		if matchesProfile(s.selected, o, s.clock()) {
			matches = append(matches, o)
		}
	}
	n := min(count, len(matches))
	result := Shortlist{Opportunities: append([]Opportunity(nil), matches[:n]...), Warning: s.warning}
	if n == 0 {
		result.Message = "No matching opportunities for selected profile " + s.selected.Name + "."
	} else if n < count {
		result.Message = fmt.Sprintf("Showing %d of %d requested opportunities; no profile rules were relaxed.", n, count)
	} else {
		result.Message = fmt.Sprintf("Showing %d opportunities.", n)
	}
	return result, nil
}
