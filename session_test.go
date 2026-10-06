package psst_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/simonteague6/psst"
)

type sourceFunc func(context.Context) ([]byte, error)

func (f sourceFunc) Fetch(ctx context.Context) ([]byte, error) { return f(ctx) }

// Synthetic records mirror the inspected listings.json fields, not upstream records.
const listings = `[
{"id":"b","company_name":"Beta","title":"Developer","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in Canada"],"date_posted":1800000000,"url":"https://example.org/b"},
{"id":"a","company_name":"Alpha","title":"Engineer","category":"Software Engineering","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA","Austin, TX"],"date_posted":1800000000,"url":"https://example.org/a"},
{"id":"old","company_name":"Old","title":"Software Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in UK"],"date_posted":1700000000,"url":"https://example.org/old"},
{"id":"inactive","company_name":"No","title":"No","category":"Software","active":false,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000001,"url":"https://example.org/no"},
{"id":"hidden","company_name":"No","title":"No","category":"Software","active":true,"is_visible":false,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000001,"url":"https://example.org/no"},
{"id":"other","company_name":"No","title":"No","category":"Product","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":1800000001,"url":"https://example.org/no"},
{"id":"season","company_name":"No","title":"No","category":"Software","active":true,"is_visible":true,"terms":["Fall 2027"],"locations":["Remote in USA"],"date_posted":1800000001,"url":"https://example.org/no"},
{"id":"office","company_name":"No","title":"Remote Engineer","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Austin, TX"],"date_posted":1800000001,"url":"https://example.org/no"},
{"id":"bad-date","company_name":"No","title":"No","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"url":"https://example.org/no"}
]`

func TestDiscoverySessionRemoteSummerShortlist(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }))
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := s.SelectProfile("Remote"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Shortlist(5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Opportunities) != 3 {
		t.Fatalf("got %d: %+v", len(got.Opportunities), got)
	}
	for i, id := range []string{"a", "b", "old"} {
		if got.Opportunities[i].ID != id {
			t.Fatalf("order: %+v", got.Opportunities)
		}
	}
	if got.Opportunities[0].SourceAddedDate != "2027-01-15" {
		t.Fatalf("wrong source date: %+v", got.Opportunities[0])
	}
	if got.Opportunities[0].Locations[0] != "Remote in USA" || got.Opportunities[1].Locations[0] != "Remote in Canada" {
		t.Fatal("source locations changed")
	}
	if !strings.Contains(got.Warning, "source-added date") {
		t.Fatalf("missing quality warning: %q", got.Warning)
	}
	if !strings.Contains(got.Message, "3 of 5") {
		t.Fatalf("small batch: %q", got.Message)
	}
}

func TestDiscoverySessionRejectsCountsAndReportsNoMatches(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) {
		return []byte(`[{"id":"in-person","company_name":"One","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Boston, MA"],"date_posted":1800000000,"url":"https://example.org/apply"}]`), nil
	}))
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.SelectProfile("Remote")
	for _, n := range []int{0, -1} {
		if _, err := s.Shortlist(n); err == nil {
			t.Fatalf("accepted %d", n)
		}
	}
	got, err := s.Shortlist(2)
	if err != nil || len(got.Opportunities) != 0 || !strings.Contains(got.Message, "No matching opportunities") {
		t.Fatalf("unexpected result %+v %v", got, err)
	}
}

func TestDiscoverySessionDoesNotReuseDataAfterFailedRefresh(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	calls := 0
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) {
		calls++
		if calls == 1 {
			return []byte(listings), nil
		}
		return nil, errors.New("offline")
	}))
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := s.Load(context.Background()); err == nil {
		t.Fatal("missing refresh error")
	}
	if _, err := s.Shortlist(1); err == nil {
		t.Fatal("silently reused old dataset")
	}
}

func TestDiscoverySessionReportsSourceFailures(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, tc := range []struct {
		name  string
		fetch sourceFunc
	}{
		{"network", func(context.Context) ([]byte, error) { return nil, errors.New("offline") }},
		{"invalid JSON", func(context.Context) ([]byte, error) { return []byte(`{`), nil }},
		{"empty feed", func(context.Context) ([]byte, error) { return []byte(`[]`), nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := psst.NewSession(tc.fetch)
			err := s.Load(context.Background())
			if err == nil || !strings.Contains(err.Error(), "refresh") {
				t.Fatalf("error %v", err)
			}
			if _, err := s.Shortlist(1); err == nil {
				t.Fatal("shortlist without dataset")
			}
		})
	}
}
