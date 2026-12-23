package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ardanlabs/malina/pkg/download"
	"github.com/urfave/cli/v2"
)

const testTag = "master-999-deadbee"

// The cases that pass the check with -u stop in download.Get before it reaches
// the network, because the requested platform has no asset.
func TestInstallComparesRequestedPlatform(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "no platform flags"},
		{name: "same processor", args: []string{"-p", "cpu"}},
		{name: "same os and processor", args: []string{"-os", "linux", "-p", "cpu"}},
		{name: "same processor with upgrade", args: []string{"-u", "-p", "cpu"}},
		{name: "other processor", args: []string{"-p", "vulkan"}, wantErr: download.ErrRecordMismatch},
		{name: "other os", args: []string{"-os", "windows"}, wantErr: download.ErrRecordMismatch},
		{name: "unknown processor with upgrade", args: []string{"-u", "-p", "foo"}, wantErr: download.ErrUnknownProcessor},
		{name: "unknown os with upgrade", args: []string{"-u", "-os", "unknown"}, wantErr: download.ErrUnknownOS},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeInstall(t, dir)

			app := &cli.App{Commands: []*cli.Command{InstallCmd}}
			args := append([]string{"malina", "install", "-q", "-lib", dir, "-v", testTag}, tt.args...)
			if err := app.Run(args); !errors.Is(err, tt.wantErr) {
				t.Errorf("install %v error = %v, want %v", tt.args, err, tt.wantErr)
			}
		})
	}
}

// writeInstall writes a Linux CPU installation that verifies offline.
func writeInstall(t *testing.T, dir string) {
	t.Helper()

	const name = "libstable-diffusion.so"
	files := map[string]string{
		name: writeFile(t, filepath.Join(dir, name), []byte(name)),
	}

	assetSHA := strings.Repeat("a", sha256.Size*2)
	release := []byte(`{"tag_name":"` + testTag + `","assets":[{"id":1,"name":"custom.zip","size":10,"digest":"sha256:` + assetSHA + `","state":"uploaded"}]}`)
	record := download.InstallRecord{
		Version:     1,
		Tag:         testTag,
		Arch:        "amd64",
		OS:          "linux",
		Processor:   "cpu",
		ReleaseHash: writeFile(t, filepath.Join(dir, download.ReleaseMetadataName), release),
		Assets:      []download.InstallAsset{{ID: 1, Name: "custom.zip", Size: 10, SHA256: assetSHA, Files: files}},
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, download.InstallRecordName), data)
}

// writeFile writes data to path and returns its SHA-256 digest.
func writeFile(t *testing.T, path string, data []byte) string {
	t.Helper()

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
