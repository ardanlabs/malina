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
		{name: "unsupported processor with upgrade", args: []string{"-u", "-os", "linux", "-p", "cuda"}, wantErr: download.ErrUnsupportedPlatform},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeInstall(t, dir, "cpu", "libstable-diffusion.so")

			app := &cli.App{Commands: []*cli.Command{InstallCmd}}
			args := append([]string{"malina", "install", "-q", "-lib", dir, "-v", testTag}, tt.args...)
			if err := app.Run(args); !errors.Is(err, tt.wantErr) {
				t.Errorf("install %v error = %v, want %v", tt.args, err, tt.wantErr)
			}
		})
	}
}

func TestRemoveStaleLibraries(t *testing.T) {
	dir := t.TempDir()
	previous := writeInstall(t, dir, "vulkan", "libstable-diffusion.so", "libggml-vulkan.so")
	writeInstall(t, dir, "cpu", "libstable-diffusion.so")
	if err := os.WriteFile(filepath.Join(dir, "libother.so"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := removeStaleLibraries(dir, previous); err != nil {
		t.Fatalf("removeStaleLibraries: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "libggml-vulkan.so")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("libggml-vulkan.so: stat error = %v, want it removed", err)
	}
	for _, name := range []string{"libstable-diffusion.so", "libother.so"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s was not kept: %v", name, err)
		}
	}
}

// writeInstall writes the named libraries and a linux install record that
// verifies offline.
func writeInstall(t *testing.T, dir string, processor string, names ...string) download.InstallRecord {
	t.Helper()

	files := make(map[string]string)
	for _, name := range names {
		files[name] = writeFile(t, filepath.Join(dir, name), []byte(name))
	}

	assetSHA := strings.Repeat("a", sha256.Size*2)
	release := []byte(`{"tag_name":"` + testTag + `","assets":[{"id":1,"name":"custom.zip","size":10,"digest":"sha256:` + assetSHA + `","state":"uploaded"}]}`)
	record := download.InstallRecord{
		Version:     1,
		Tag:         testTag,
		Arch:        "amd64",
		OS:          "linux",
		Processor:   processor,
		ReleaseHash: writeFile(t, filepath.Join(dir, download.ReleaseMetadataName), release),
		Assets:      []download.InstallAsset{{ID: 1, Name: "custom.zip", Size: 10, SHA256: assetSHA, Files: files}},
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, download.InstallRecordName), data)

	return record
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
