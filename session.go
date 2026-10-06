package psst

import (
	"context"
	"errors"
	"fmt"
	"net/url"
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
}

func NewSession(source Source) *Session { return &Session{source: source} }

// NewCachedSession retains validated source data between launches at cachePath.
// now is the clock used to record the download time, not source-added dates.
func NewCachedSession(source Source, cachePath string, now func() time.Time) *Session {
	return &Session{source: source, cachePath: cachePath, now: now}
}

func (s *Session) Load(ctx context.Context) error {
	s.loaded = false
	s.opportunities = nil
	s.warning = ""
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
		if !r.Active || !r.Visible || (r.Category != "Software" && r.Category != "Software Engineering") || !contains(r.Terms, "Summer 2027") || !remote(r.Locations) {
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
	return r.ID != "" && r.Company != "" && r.Role != "" && r.Category != "" && len(r.Terms) > 0 && r.DatePosted > 0 && len(r.Locations) > 0 && err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

// Source locations explicitly designate remote work; geography remains exactly as supplied.
func remote(locations []string) bool {
	for _, v := range locations {
		if strings.EqualFold(strings.TrimSpace(v), "Remote") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(v)), "remote in ") {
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
	n := min(count, len(s.opportunities))
	result := Shortlist{Opportunities: append([]Opportunity(nil), s.opportunities[:n]...), Warning: s.warning}
	if n == 0 {
		result.Message = "No matching opportunities for Remote (any source-designated geography), Summer 2027, Software."
	} else if n < count {
		result.Message = fmt.Sprintf("Showing %d of %d requested opportunities; no profile rules were relaxed.", n, count)
	} else {
		result.Message = fmt.Sprintf("Showing %d opportunities.", n)
	}
	return result, nil
}
