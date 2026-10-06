package scripts_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
	var versions map[string]string
	if err := json.Unmarshal(manifest, &versions); err != nil {
		t.Fatal(err)
	}
	if _, exists := versions["."]; exists {
		t.Fatal("manifest must not claim 0.1.0 has already been released")
	}
}
