package psst

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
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
	cachePath     string
	now           func() time.Time
	opportunities []Opportunity
	warning       string
	loaded        bool
	profiles      []Profile
	selected      Profile
	configPath    string
	createdConfig bool
	clock         func() time.Time
	decisionsPath string
	decisions     map[string]Decision
	batchCount    int
	seen          map[string]bool
	batchProfile  Profile
	batchTime     time.Time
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

// NewCachedSession retains validated source data between launches at cachePath.
// now is the clock used to record the download time, not source-added dates.
func NewCachedSession(source Source, cachePath string, now func() time.Time) *Session {
	return &Session{source: source, cachePath: cachePath, now: now, clock: time.Now}
}

func (s *Session) Load(ctx context.Context) error {
	s.loaded = false
	s.batchCount = 0
	s.seen = nil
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
	if s.decisionsPath == "" {
		s.decisionsPath = filepath.Join(filepath.Dir(path), "decisions.json")
	}
	s.decisions, err = readDecisions(s.decisionsPath)
	if err != nil {
		return fmt.Errorf("read decisions %s: %w; repair the file and retry", s.decisionsPath, err)
	}
	data, err := s.source.Fetch(ctx)
	if err == nil {
		err = s.loadDataset(data)
	}
	if err == nil {
		if s.cachePath != "" {
			clock := s.now
			if clock == nil {
				clock = time.Now
			}
			if saveErr := writeCache(s.cachePath, cachedDataset{DownloadedAt: clock().UTC(), Data: data}); saveErr != nil {
				s.warning = strings.TrimSpace(s.warning + " Cache save failed: " + saveErr.Error() + "; this download may not be available offline.")
			}
		}
		return nil
	}
	if s.cachePath != "" {
		cached, readErr := readCache(s.cachePath)
		if readErr == nil {
			readErr = s.loadDataset(cached.Data)
		}
		if readErr == nil {
			s.warning = fmt.Sprintf("Cached dataset (downloaded %s UTC): refresh failed: %v. %s", cached.DownloadedAt.UTC().Format("2006-01-02 15:04"), err, s.warning)
			return nil
		}
		return fmt.Errorf("refresh failed: %w; no usable cache (%v); check your connection and retry", err, readErr)
	}
	return fmt.Errorf("refresh failed: %w; check your connection and retry", err)
}

func (s *Session) loadDataset(data []byte) error {
	records, err := source.Parse(data)
	if err != nil {
		return fmt.Errorf("invalid source JSON: %w", err)
	}
	if len(records) == 0 {
		return errors.New("source dataset is empty; retry later")
	}
	opportunities := make([]Opportunity, 0)
	invalid := 0
	valid := 0
	ids := make(map[string]bool)
	for _, r := range records {
		usable := validListing(r)
		if usable {
			valid++
		}
		if !r.Active || !r.Visible || (r.Category != "Software" && r.Category != "Software Engineering") {
			continue
		}
		if !usable || ids[r.ID] {
			invalid++
			continue
		}
		ids[r.ID] = true
		opportunities = append(opportunities, Opportunity{ID: r.ID, Company: r.Company, Role: r.Role, Locations: r.Locations, Seasons: r.Terms, SourceAddedDate: time.Unix(r.DatePosted, 0).UTC().Format("2006-01-02"), ApplicationURL: r.URL, added: r.DatePosted})
	}
	if valid == 0 {
		return errors.New("source dataset has no valid listings; retry later")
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
func validListing(r source.Listing) bool {
	u, err := url.Parse(r.URL)
	return strings.TrimSpace(r.ID) != "" && strings.TrimSpace(r.Company) != "" && strings.TrimSpace(r.Role) != "" && strings.TrimSpace(r.Category) != "" && nonblankValues(r.Terms) && r.DatePosted > 0 && nonblankValues(r.Locations) && err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func nonblankValues(values []string) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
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
	s.batchCount = count
	s.batchProfile = s.selected
	s.batchTime = s.clock()
	s.seen = make(map[string]bool)
	result := s.nextBatch()
	if len(result.Opportunities) == 0 {
		result.Message = "No matching opportunities for selected profile " + s.batchProfile.Name + "."
	}
	return result, nil
}

// ShowMore selects another batch from this run's snapshot, retaining the original count.
func (s *Session) ShowMore() (Shortlist, error) {
	if !s.loaded || s.batchCount == 0 {
		return Shortlist{}, errors.New("select a profile and positive requested count before show more")
	}
	result := s.nextBatch()
	if len(result.Opportunities) == 0 {
		result.Message = "No more matching opportunities for selected profile " + s.batchProfile.Name + "."
	}
	return result, nil
}

func (s *Session) nextBatch() Shortlist {
	result := Shortlist{Warning: s.warning}
	for _, o := range s.opportunities {
		if len(result.Opportunities) == s.batchCount {
			break
		}
		if s.seen[o.ID] || !matchesProfile(s.batchProfile, o, s.batchTime) {
			continue
		}
		if _, excluded := s.decisions[o.ID]; excluded {
			continue
		}
		result.Opportunities = append(result.Opportunities, o)
		s.seen[o.ID] = true
	}
	n := len(result.Opportunities)
	if n < s.batchCount {
		result.Message = fmt.Sprintf("Showing %d of %d requested opportunities; no profile rules were relaxed.", n, s.batchCount)
	} else {
		result.Message = fmt.Sprintf("Showing %d opportunities.", n)
	}
	return result
}
