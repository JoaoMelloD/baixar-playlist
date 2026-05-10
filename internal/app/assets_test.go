package app

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCurrentPlatformSupportsOnlyV1Targets(t *testing.T) {
	platform, err := currentPlatform()
	switch runtime.GOOS + "-" + runtime.GOARCH {
	case "linux-amd64", "windows-amd64":
		if err != nil {
			t.Fatalf("currentPlatform returned error: %v", err)
		}
		if platform != runtime.GOOS+"-"+runtime.GOARCH {
			t.Fatalf("platform = %q", platform)
		}
	default:
		if err == nil {
			t.Fatalf("expected unsupported platform error, got %q", platform)
		}
	}
}

func TestExtractAssetWritesExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits are not meaningful on windows")
	}
	tmp := t.TempDir()
	path, err := extractAsset("linux-amd64", "yt-dlp", tmp)
	if err != nil {
		t.Fatalf("extractAsset returned error: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatalf("asset is not executable: %s", info.Mode().Perm())
	}
	if filepath.Base(path) != "yt-dlp" {
		t.Fatalf("path = %q", path)
	}
}
