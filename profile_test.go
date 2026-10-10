package psst_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/simonteague6/psst"
)

const profileFeed = `[
{"id":"ca","company_name":"CA","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["San Jose, CA","Boston, MA"],"date_posted":1800000000,"url":"https://example.org/ca"},
{"id":"ca-name","company_name":"CA Name","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["California"],"date_posted":1800000000,"url":"https://example.org/name"},
{"id":"other","company_name":"Other","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Austin, TX"],"date_posted":1800000000,"url":"https://example.org/other"},
{"id":"unknown","company_name":"Unknown","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Unspecified"],"date_posted":1800000000,"url":"https://example.org/unknown"},
{"id":"remote","company_name":"Remote","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"],"locations":["Remote in Canada","Austin, TX"],"date_posted":1800000000,"url":"https://example.org/remote"},
{"id":"fall","company_name":"Fall","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Fall 2027"],"locations":["Seattle, WA"],"date_posted":1800000000,"url":"https://example.org/fall"}
]`

func TestProfileBootstrapAndSelection(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "custom"))
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(profileFeed), nil }))
	s.SetClock(func() time.Time { return time.Unix(1800000000, 0) })
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "custom", "psst", "profiles.toml")
	if s.ConfigPath() != path {
		t.Fatalf("path %q", s.ConfigPath())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !s.CreatedConfig() || !strings.Contains(string(data), "Fall 2027") {
		t.Fatalf("bootstrap: %s", data)
	}
	if len(s.Profiles()) != 3 {
		t.Fatalf("profiles: %v", s.Profiles())
	}
	for _, tc := range []struct {
		name string
		ids  string
	}{
		{"California in-person", "ca,ca-name"}, {"Other in-person", "ca,other,remote"}, {"Remote", "remote"},
	} {
		if err := s.SelectProfile(tc.name); err != nil {
			t.Fatal(err)
		}
		result, err := s.Shortlist(20)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, o := range result.Opportunities {
			ids = append(ids, o.ID)
		}
		if strings.Join(ids, ",") != tc.ids {
			t.Fatalf("%s got %v want %s", tc.name, ids, tc.ids)
		}
	}
	original := string(data)
	s2 := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(profileFeed), nil }))
	if err := s2.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(path)
	if s2.CreatedConfig() || string(after) != original {
		t.Fatal("existing configuration overwritten")
	}
}

func TestProfileSettingsSeasonsLocationsAndAge(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	path := filepath.Join(root, "psst", "profiles.toml")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	config := `[[profiles]]
name = "Seattle"
seasons = ["Fall 2027"]
include_locations = ["Seattle"]
max_age_days = 7
[[profiles]]
name = "Recent elsewhere"
seasons = ["Summer 2027"]
exclude_locations = ["CA"]
max_age_days = 7
[[profiles]]
name = "All ages"
seasons = ["Summer 2027"]
include_locations = ["Texas"]
[[profiles]]
name = "City and state"
seasons = ["Summer 2027"]
include_locations = ["San Jose, California"]
`
	if err := os.WriteFile(path, []byte(config), 0600); err != nil {
		t.Fatal(err)
	}
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(profileFeed), nil }))
	s.SetClock(func() time.Time { return time.Unix(1800000000, 0).Add(7 * 24 * time.Hour) })
	if err := s.Load(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, ids string }{{"Seattle", "fall"}, {"Recent elsewhere", "ca,other,remote"}, {"All ages", "other,remote"}, {"City and state", "ca"}} {
		if err := s.SelectProfile(tc.name); err != nil {
			t.Fatal(err)
		}
		got, err := s.Shortlist(20)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, o := range got.Opportunities {
			ids = append(ids, o.ID)
		}
		if strings.Join(ids, ",") != tc.ids {
			t.Fatalf("%s got %v", tc.name, ids)
		}
	}
	s.SetClock(func() time.Time { return time.Unix(1800000000, 0).Add(7*24*time.Hour + time.Second) })
	s.SelectProfile("Recent elsewhere")
	got, _ := s.Shortlist(20)
	if len(got.Opportunities) != 0 {
		t.Fatalf("age boundary: %+v", got)
	}
}

func TestProfileWithoutSeasonsIncludesAllSeasons(t *testing.T) {
	for _, seasons := range []string{"", "seasons = []\n"} {
		t.Run(seasons, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", root)
			path := filepath.Join(root, "psst", "profiles.toml")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			config := "[[profiles]]\nname = \"Texas\"\n" + seasons + "include_locations = [\"Texas\"]\n"
			if err := os.WriteFile(path, []byte(config), 0600); err != nil {
				t.Fatal(err)
			}
			feed := strings.Replace(profileFeed, `"id":"other","company_name":"Other","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"]`, `"id":"other","company_name":"Other","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["N/A"]`, 1)
			feed = strings.Replace(feed, `"id":"remote","company_name":"Remote","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Summer 2027"]`, `"id":"remote","company_name":"Remote","title":"Intern","category":"Software","active":true,"is_visible":true,"terms":["Winter 2028"]`, 1)
			s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(feed), nil }))
			if err := s.Load(context.Background()); err != nil {
				t.Fatal(err)
			}
			got, err := s.Shortlist(20)
			if err != nil {
				t.Fatal(err)
			}
			var ids []string
			for _, o := range got.Opportunities {
				ids = append(ids, o.ID)
			}
			if strings.Join(ids, ",") != "other,remote" {
				t.Fatalf("all-season Texas profile got %v", ids)
			}
		})
	}
}

func TestInvalidProfilePreservesFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	path := filepath.Join(root, "psst", "profiles.toml")
	os.MkdirAll(filepath.Dir(path), 0700)
	content := `[[profiles]]
name = "Bad"
seasons = []
max_age_days = -2
`
	os.WriteFile(path, []byte(content), 0600)
	s := psst.NewSession(sourceFunc(func(context.Context) ([]byte, error) { return []byte(profileFeed), nil }))
	err := s.Load(context.Background())
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("error %v", err)
	}
	after, _ := os.ReadFile(path)
	if string(after) != content {
		t.Fatal("invalid file modified")
	}
}
