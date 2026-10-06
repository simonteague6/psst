package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestOpenBrowserReportsLauncherFailure(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("browser launcher is only configured for Linux and macOS")
	}
	name := "open"
	if runtime.GOOS == "linux" {
		name = "xdg-open"
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 23\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if err := openBrowser("https://example.org/apply"); err == nil || !strings.Contains(err.Error(), "exit status 23") {
		t.Fatalf("launcher exit should be reported: %v", err)
	}
}

func TestReleaseBuildsVersionedStandaloneExecutables(t *testing.T) {
	root := filepath.Join("..", "..")
	out := t.TempDir()
	build := exec.Command("sh", filepath.Join(root, "scripts", "build-release.sh"), "v1.2.3", out)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build release: %v\n%s", err, output)
	}
	for _, platform := range []struct{ os, arch string }{{"darwin", "arm64"}, {"darwin", "amd64"}, {"linux", "amd64"}, {"linux", "arm64"}} {
		name := "psst_v1.2.3_" + platform.os + "_" + platform.arch
		path := filepath.Join(out, name)
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 || info.Mode()&0111 == 0 {
			t.Fatalf("%s missing or not executable: %v", name, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if platform.os == "linux" && !bytes.HasPrefix(data, []byte("\x7fELF")) {
			t.Fatalf("%s is not ELF", name)
		}
		if platform.os == runtime.GOOS && platform.arch == runtime.GOARCH {
			cmd := exec.Command(path, "--version")
			output, err := cmd.CombinedOutput()
			if err != nil || strings.TrimSpace(string(output)) != "psst v1.2.3" {
				t.Fatalf("%s --version: %v, %q", name, err, output)
			}
		}
	}
	bad := exec.Command("sh", filepath.Join(root, "scripts", "build-release.sh"), "latest", filepath.Join(out, "bad"))
	if output, err := bad.CombinedOutput(); err == nil {
		t.Fatalf("accepted non-SemVer version: %s", output)
	}
}
