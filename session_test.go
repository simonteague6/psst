package psst_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

func cachedRemoteShortlist(t *testing.T, s *psst.Session, count int) (psst.Shortlist, error) {
	t.Helper()
	if err := s.SelectProfile("Remote"); err != nil {
		t.Fatal(err)
	}
	return s.Shortlist(count)
}

func TestDiscoverySessionFallsBackAcrossLaunchesWithDownloadTime(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "psst", "listings.json")
	first := time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC)
	s := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }), path, func() time.Time { return first })
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	fresh, err := cachedRemoteShortlist(t, s, 1)
	if err != nil || strings.Contains(fresh.Warning, "Cached") {
		t.Fatalf("fresh: %+v %v", fresh, err)
	}
	s = psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, func() time.Time { return first.Add(48 * time.Hour) })
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cachedRemoteShortlist(t, s, 1)
	if err != nil || len(got.Opportunities) != 1 || got.Opportunities[0].ID != "a" || got.Opportunities[0].SourceAddedDate != "2027-01-15" || !strings.Contains(got.Warning, "Cached") || !strings.Contains(got.Warning, "2027-01-16 10:30") || !strings.Contains(got.Warning, "offline") {
		t.Fatalf("fallback: %+v %v", got, err)
	}
}

func TestDiscoverySessionSuccessfulRefreshReplacesCacheWithoutChangingCurrentSnapshot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "psst", "listings.json")
	first := time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC)
	old := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }), path, func() time.Time { return first })
	if err := old.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	newData := strings.Replace(listings, `"id":"b"`, `"id":"new"`, 1)
	newData = strings.Replace(newData, `"date_posted":1800000000`, `"date_posted":1800000001`, 1)
	updated := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(newData), nil }), path, func() time.Time { return first.Add(time.Hour) })
	if err := updated.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	before, _ := cachedRemoteShortlist(t, old, 1)
	if before.Opportunities[0].ID != "a" {
		t.Fatalf("old snapshot changed: %+v", before)
	}
	fallback := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, nil)
	if err := fallback.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cachedRemoteShortlist(t, fallback, 1)
	if err != nil || got.Opportunities[0].ID != "new" || !strings.Contains(got.Warning, "2027-01-16 11:30") {
		t.Fatalf("replacement: %+v %v", got, err)
	}
}

func TestDiscoverySessionInvalidRefreshPreservesValidCache(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "psst", "listings.json")
	clock := func() time.Time { return time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC) }
	good := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }), path, clock)
	if err := good.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"{", "[]", `[{"id":"broken","active":true,"is_visible":true,"category":"Software","terms":["Summer 2027"],"locations":["Remote"],"date_posted":0}]`, `[{"id":"x","company_name":"X","title":"Intern","locations":["Remote"],"date_posted":1800000000,"url":"https://example.org/x"}]`} {
		s := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(bad), nil }), path, clock)
		if err := s.Load(context.Background()); err != nil {
			t.Fatalf("refresh %q: %v", bad, err)
		}
		result, err := cachedRemoteShortlist(t, s, 1)
		if err != nil || len(result.Opportunities) != 1 || result.Opportunities[0].ID != "a" || !strings.Contains(result.Warning, "Cached") {
			t.Fatalf("refresh %q: %+v %v", bad, result, err)
		}
	}
	s := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, clock)
	if err := s.Load(context.Background()); err != nil {
		t.Fatal("cache replaced by invalid data:", err)
	}
}

func TestDiscoverySessionBlankMetadataRefreshPreservesCacheAcrossLaunches(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(t.TempDir(), "psst", "listings.json")
	first := time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC)
	good := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }), path, func() time.Time { return first })
	if err := good.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ field, old, replacement string }{
		{"terms", `"terms":["Summer 2027"]`, `"terms":[" "]`},
		{"locations", `"locations":["Remote in USA"]`, `"locations":[""]`},
	} {
		bad := strings.Replace(string(batchFeed(1)), tc.old, tc.replacement, 1)
		s := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(bad), nil }), path, func() time.Time { return first.Add(time.Hour) })
		if err := s.Load(context.Background()); err != nil {
			t.Fatalf("refresh with blank %s: %v", tc.field, err)
		}
		got, err := cachedRemoteShortlist(t, s, 1)
		if err != nil || len(got.Opportunities) != 1 || got.Opportunities[0].ID != "a" || !strings.Contains(got.Warning, "Cached") {
			t.Fatalf("fallback for blank %s: %+v %v", tc.field, got, err)
		}
	}
	offline := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, nil)
	if err := offline.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cachedRemoteShortlist(t, offline, 1)
	if err != nil || len(got.Opportunities) != 1 || got.Opportunities[0].ID != "a" || !strings.Contains(got.Warning, "2027-01-16 10:30") {
		t.Fatalf("cache overwritten: %+v %v", got, err)
	}
}

func TestDiscoverySessionCacheFailuresAreVisible(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	path := filepath.Join(root, "cache.json")
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return time.Date(2027, 1, 16, 10, 30, 0, 0, time.UTC) }
	s := psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return nil, errors.New("offline") }), path, clock)
	if err := s.Load(context.Background()); err == nil || !strings.Contains(err.Error(), "no usable cache") {
		t.Fatalf("corrupt cache: %v", err)
	}
	if _, err := s.Shortlist(1); err == nil {
		t.Fatal("shortlist from corrupt cache")
	}
	// An occupied parent path forces a save failure without relying on permissions (root can write anywhere).
	blocked := filepath.Join(root, "occupied")
	if err := os.WriteFile(blocked, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	s = psst.NewCachedSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }), filepath.Join(blocked, "cache.json"), clock)
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := cachedRemoteShortlist(t, s, 1)
	if err != nil || len(got.Opportunities) != 1 || !strings.Contains(got.Warning, "Cache save failed") {
		t.Fatalf("save failure: %+v %v", got, err)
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

func TestDiscoverySessionShowMoreUsesOriginalCountAndStableSnapshot(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	feed := batchFeed(12)
	fetches := 0
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { fetches++; return feed, nil }))
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := s.SelectProfile("Remote"); err != nil {
		t.Fatal(err)
	}
	first, err := s.Shortlist(5)
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, first, "id-01", "id-02", "id-03", "id-04", "id-05")
	if err := s.Decide("id-01", psst.Applied); err != nil {
		t.Fatal(err)
	}
	if err := s.Decide("id-02", psst.Dismissed); err != nil {
		t.Fatal(err)
	}
	if err := s.Undo("id-02"); err != nil {
		t.Fatal(err)
	}
	second, err := s.ShowMore()
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, second, "id-06", "id-07", "id-08", "id-09", "id-10")
	if fetches != 1 {
		t.Fatalf("show more fetched source %d times", fetches)
	}
	third, err := s.ShowMore()
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, third, "id-11", "id-12")
	if !strings.Contains(third.Message, "2 of 5") {
		t.Fatal(third.Message)
	}
	empty, err := s.ShowMore()
	if err != nil || len(empty.Opportunities) != 0 || !strings.Contains(empty.Message, "No more matching opportunities") {
		t.Fatalf("exhaustion: %+v %v", empty, err)
	}
	fresh := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return feed, nil }))
	if err := fresh.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	fresh.SelectProfile("Remote")
	again, err := fresh.Shortlist(5)
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, again, "id-02", "id-03", "id-04", "id-05", "id-06")
}

func TestDiscoverySessionShowMoreThreeAtATimeRespectsCurrentExclusions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return batchFeed(8), nil }))
	if _, err := s.ShowMore(); err == nil {
		t.Fatal("show more before count")
	}
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.SelectProfile("Remote")
	first, err := s.Shortlist(3)
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, first, "id-01", "id-02", "id-03")
	if err := s.Decide("id-04", psst.Dismissed); err != nil {
		t.Fatal(err)
	}
	second, err := s.ShowMore()
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, second, "id-05", "id-06", "id-07")
	third, err := s.ShowMore()
	if err != nil {
		t.Fatal(err)
	}
	assertBatchIDs(t, third, "id-08")
	if !strings.Contains(third.Message, "1 of 3") {
		t.Fatal(third.Message)
	}
}

func batchFeed(n int) []byte {
	var rows []string
	for i := 1; i <= n; i++ {
		// First two have equal source-added dates; source ID breaks the tie.
		date := 1800000100 - int64(i)
		if i <= 2 {
			date = 1800000100
		}
		rows = append(rows, fmt.Sprintf(`{"id":"id-%02d","company_name":"Synthetic %d","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA"],"date_posted":%d,"url":"https://example.org/%d"}`, i, i, date, i))
	}
	return []byte("[" + strings.Join(rows, ",") + "]")
}

func assertBatchIDs(t *testing.T, batch psst.Shortlist, want ...string) {
	t.Helper()
	if len(batch.Opportunities) != len(want) {
		t.Fatalf("wanted %v, got %+v", want, batch)
	}
	for i, id := range want {
		if batch.Opportunities[i].ID != id {
			t.Fatalf("wanted %v, got %+v", want, batch)
		}
	}
}

func TestDiscoverySessionDecisionsAcrossProfilesAndRestart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	feed := []byte(`[{"id":"same","company_name":"First","title":"Old title","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA","San Francisco, CA"],"date_posted":1800000000,"url":"https://example.org/one"},{"id":"untouched","company_name":"Second","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in USA","San Francisco, CA"],"date_posted":1700000000,"url":"https://example.org/two"}]`)
	newSession := func(data []byte) *psst.Session {
		s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return data, nil }))
		if err := s.Load(context.Background()); err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := newSession(feed)
	s.SelectProfile("Remote")
	before, _ := s.Shortlist(2)
	if len(before.Opportunities) != 2 {
		t.Fatalf("initial: %+v", before)
	}
	if err := s.Decide("same", psst.Applied); err != nil {
		t.Fatal(err)
	}
	unchanged, _ := s.Shortlist(2)
	if len(unchanged.Opportunities) != 1 || unchanged.Opportunities[0].ID != "untouched" {
		t.Fatalf("exclusions: %+v", unchanged)
	}
	history := s.History()
	if len(history) != 1 || history[0].Status != psst.Applied {
		t.Fatalf("history: %+v", history)
	}
	renamed := []byte(strings.Replace(string(feed), "Old title", "New title", 1))
	restarted := newSession(renamed)
	restarted.SelectProfile("California in-person")
	got, _ := restarted.Shortlist(2)
	if len(got.Opportunities) != 1 || got.Opportunities[0].ID != "untouched" {
		t.Fatalf("across profile: %+v", got)
	}
	if err := restarted.Decide("untouched", psst.Dismissed); err != nil {
		t.Fatal(err)
	}
	if err := restarted.Undo("same"); err != nil {
		t.Fatal(err)
	}
	next := newSession(renamed)
	next.SelectProfile("Remote")
	got, _ = next.Shortlist(2)
	if len(got.Opportunities) != 1 || got.Opportunities[0].ID != "same" || got.Opportunities[0].Role != "New title" {
		t.Fatalf("undo after restart: %+v", got)
	}
	history = next.History()
	if len(history) != 1 || history[0].ID != "untouched" || history[0].Status != psst.Dismissed {
		t.Fatalf("history after undo: %+v", history)
	}
}

func TestDiscoverySessionFailedDecisionSaveKeepsPriorDecisions(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(listings), nil }))
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.SelectProfile("Remote")
	if err := s.Decide("a", psst.Applied); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("occupied"), 0600); err != nil {
		t.Fatal(err)
	}
	s.SetDecisionsPath(filepath.Join(blocked, "decisions.json"))
	if err := s.Decide("b", psst.Dismissed); err == nil {
		t.Fatal("false success on failed save")
	}
	if err := s.Undo("a"); err == nil {
		t.Fatal("false undo on failed save")
	}
	history := s.History()
	if len(history) != 1 || history[0].ID != "a" || history[0].Status != psst.Applied {
		t.Fatalf("failed save changed status: %+v", history)
	}
	got, _ := s.Shortlist(5)
	if len(got.Opportunities) != 2 || got.Opportunities[0].ID != "b" {
		t.Fatalf("failed save changed shortlist: %+v", got)
	}
}
