package scripts_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestReleasePleaseStartsAtZeroOneZeroWithoutPrematureVersionBumps(t *testing.T) {
	root := filepath.Join("..", "release-please-config.json")
	data, err := os.ReadFile(root)
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Packages map[string]struct {
			ReleaseType       string `json:"release-type"`
			InitialVersion    string `json:"initial-version"`
			BumpMinorPreMajor bool   `json:"bump-minor-pre-major"`
			BumpPatchForMinor bool   `json:"bump-patch-for-minor-pre-major"`
		} `json:"packages"`
		Draft            bool `json:"draft"`
		ForceTagCreation bool `json:"force-tag-creation"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	pkg := config.Packages["."]
	if pkg.ReleaseType != "go" || pkg.InitialVersion != "0.1.0" || !pkg.BumpMinorPreMajor || pkg.BumpPatchForMinor || !config.Draft || !config.ForceTagCreation {
		t.Fatalf("unexpected release policy: %+v, %+v", pkg, config)
	}
	manifest, err := os.ReadFile(filepath.Join("..", ".release-please-manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateReleaseManifest(manifest); err != nil {
		t.Fatal(err)
	}
}

var releaseVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func validateReleaseManifest(data []byte) error {
	var versions map[string]string
	if err := json.Unmarshal(data, &versions); err != nil {
		return err
	}
	if versions == nil || len(versions) > 1 {
		return fmt.Errorf("manifest must contain either no versions or only the root version")
	}
	for path, version := range versions {
		parts := strings.Split(version, ".")
		if path != "." || !releaseVersion.MatchString(version) || (parts[0] == "0" && parts[1] == "0") {
			return fmt.Errorf("invalid release manifest entry %q: %q", path, version)
		}
	}
	return nil
}

func TestReleaseManifestAcceptsBootstrapAndReleasedVersions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		data    string
		wantErr bool
	}{
		{"bootstrap", `{}`, false},
		{"first release", `{".":"0.1.0"}`, false},
		{"patch release", `{".":"0.1.1"}`, false},
		{"later minor", `{".":"0.2.0"}`, false},
		{"major release", `{".":"1.0.0"}`, false},
		{"invalid version", `{".":"not-a-version"}`, true},
		{"premature version", `{".":"0.0.1"}`, true},
		{"leading zero", `{".":"0.01.0"}`, true},
		{"other package", `{"other":"0.1.0"}`, true},
		{"null manifest", `null`, true},
		{"malformed JSON", `{`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateReleaseManifest([]byte(tc.data))
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateReleaseManifest(%s) error = %v, wantErr %v", tc.data, err, tc.wantErr)
			}
		})
	}
}
