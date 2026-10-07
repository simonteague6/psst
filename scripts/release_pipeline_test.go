package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBuildReleaseProducesFourBinariesAndChecksums(t *testing.T) {
	out := t.TempDir()
	command := exec.Command("sh", "build-release.sh", "v0.1.0", out)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build release: %v\n%s", err, output)
	}
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("expected four executables and SHA256SUMS, got %v", entries)
	}
	checksums, err := os.ReadFile(filepath.Join(out, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"darwin_arm64", "darwin_amd64", "linux_arm64", "linux_amd64"} {
		name := "psst_v0.1.0_" + target
		if !strings.Contains(string(checksums), "  "+name+"\n") {
			t.Errorf("missing checksum for %s", name)
		}
		if target == runtime.GOOS+"_"+runtime.GOARCH {
			binary := exec.Command(filepath.Join(out, name), "--version")
			if version, err := binary.CombinedOutput(); err != nil || string(version) != "psst v0.1.0\n" {
				t.Errorf("%s --version: %q, %v", name, version, err)
			}
		}
	}
	verify := exec.Command("sh", "-c", "cd \"$1\" && shasum -a 256 -c SHA256SUMS", "sh", out)
	if output, err := verify.CombinedOutput(); err != nil {
		t.Errorf("checksum verification: %v\n%s", err, output)
	}
}
