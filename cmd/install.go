package cmd

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ardanlabs/malina/pkg/download"
	"github.com/urfave/cli/v2"
)

// InstallCmd installs stable-diffusion.cpp shared libraries into a local
// directory.
var InstallCmd = &cli.Command{
	Name:  "install",
	Usage: "Install stable-diffusion.cpp libraries used by malina",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:        "version",
			Aliases:     []string{"v"},
			Usage:       `version of stable-diffusion.cpp to install (VERSION or VERSION@sha256:<manifest-digest>; default is the authenticated malina-pinned version, pass "latest" to query the GitHub releases API)`,
			DefaultText: download.DefaultSDVersion,
		},
		&cli.StringFlag{
			Name:        "lib",
			Aliases:     []string{"l"},
			Usage:       "path to stable-diffusion.cpp compiled library files",
			DefaultText: "~/.kronk/malina-libraries/<os>/<arch>/<backend>",
		},
		&cli.StringFlag{
			Name:    "processor",
			Aliases: []string{"p"},
			Usage:   "backend to use (cpu, cuda, metal, vulkan, rocm)",
			Value:   "",
		},
		&cli.StringFlag{
			Name:  "os",
			Usage: "operating system to install for (linux, windows, darwin)",
			Value: runtime.GOOS,
		},
		&cli.BoolFlag{
			Name:    "upgrade",
			Aliases: []string{"u"},
			Usage:   "upgrade existing installation",
			Value:   false,
		},
		&cli.BoolFlag{
			Name:    "quiet",
			Aliases: []string{"q"},
			Usage:   "suppress output during installation",
			Value:   false,
		},
	},
	Action: func(c *cli.Context) error {
		return runInstall(c)
	},
}

func runInstall(c *cli.Context) error {
	libPath := c.String("lib")
	version := c.String("version")
	processor := c.String("processor")
	osInstall := c.String("os")
	upgrade := c.Bool("upgrade")
	quiet := c.Bool("quiet")

	if processor == "" {
		processor = defaultProcessor(osInstall, quiet)
	}
	if libPath == "" {
		libPath = download.LibrariesDir(runtime.GOARCH, osInstall, processor)
	}

	switch version {
	case "":
		// Use the malina-pinned default. Avoids hitting the GitHub
		// releases API for first installs and CI runs.
		version = download.DefaultSDVersion
	case "latest":
		v, err := download.SDLatestVersion()
		if err != nil {
			return fmt.Errorf("could not obtain latest version: %w", err)
		}
		version = v
	}

	// A directory without a readable record leaves previous empty, so nothing
	// is removed after the install.
	previous, _ := download.ReadInstallRecord(libPath)

	if download.AlreadyInstalled(libPath) {
		report, verifyErr := download.VerifyInstall(c.Context, libPath, version)
		if verifyErr == nil {
			verifyErr = checkRequestedPlatform(c, previous)
		}
		if verifyErr == nil && report.OK() {
			fmt.Println("stable-diffusion.cpp", version, "already installed and verified at", libPath)
			return nil
		}
		if !upgrade {
			if verifyErr != nil {
				return fmt.Errorf("verify existing stable-diffusion.cpp installation (reinstall with --upgrade): %w", verifyErr)
			}
			return fmt.Errorf("verify existing stable-diffusion.cpp installation: %d changed and %d missing files", report.Changed, report.Missing)
		}
	}

	if !quiet {
		fmt.Println("installing stable-diffusion.cpp", version, "to", libPath)
	} else {
		download.ProgressTracker = nil
	}

	if err := download.Get(runtime.GOARCH, osInstall, processor, version, libPath); err != nil {
		return fmt.Errorf("failed to download stable-diffusion.cpp: %w", err)
	}
	if previous.OS != osInstall || previous.Processor != processor {
		if err := removeStaleLibraries(libPath, previous); err != nil {
			return fmt.Errorf("remove libraries of the previous backend: %w", err)
		}
	}

	if !quiet {
		fmt.Println("done.")
	}
	return nil
}

// checkRequestedPlatform reports whether the installed libraries are the ones
// asked for with -os and -p. A flag that was not passed is not compared, so a
// plain `malina install` keeps accepting any verified backend.
func checkRequestedPlatform(c *cli.Context, installed download.InstallRecord) error {
	if osInstall := c.String("os"); c.IsSet("os") && osInstall != installed.OS {
		return fmt.Errorf("%w: installed os %s, requested %s", download.ErrRecordMismatch, installed.OS, osInstall)
	}
	if processor := c.String("processor"); processor != "" && processor != installed.Processor {
		return fmt.Errorf("%w: installed processor %s, requested %s", download.ErrRecordMismatch, installed.Processor, processor)
	}
	return nil
}

// removeStaleLibraries deletes the files listed in the previous install record
// that the current one does not list. Every libggml-* left in libPath is loaded
// as a backend, so a switch from vulkan to cpu must not keep the vulkan one.
func removeStaleLibraries(libPath string, previous download.InstallRecord) error {
	current, err := download.ReadInstallRecord(libPath)
	if err != nil {
		return err
	}

	stale := make(map[string]string)
	for _, asset := range previous.Assets {
		maps.Copy(stale, asset.Files)
		maps.Copy(stale, asset.Links)
	}
	for _, asset := range current.Assets {
		for name := range asset.Files {
			delete(stale, name)
		}
		for name := range asset.Links {
			delete(stale, name)
		}
	}

	for name := range stale {
		if filepath.Base(name) != name {
			continue
		}
		if err := os.Remove(filepath.Join(libPath, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// defaultProcessor picks a sensible backend per OS, matching how
// leejet/stable-diffusion.cpp ships release artifacts. CUDA is auto-
// selected on Windows when nvidia-smi is on PATH; Vulkan and ROCm are
// never picked automatically (users opt in with `-p vulkan|rocm`).
//
// On Linux, CUDA is intentionally NOT auto-selected because upstream
// ships no Linux/CUDA asset; users on a CUDA box should pass `-p vulkan`
// (or `-p rocm` for AMD).
func defaultProcessor(osInstall string, quiet bool) string {
	switch osInstall {
	case "darwin":
		return "metal"
	case "windows":
		if cudaInstalled, cudaVersion := download.HasCUDA(); cudaInstalled {
			if !quiet {
				fmt.Printf("CUDA detected (version %s), using CUDA build\n", cudaVersion)
			}
			return "cuda"
		}
		return "cpu"
	default:
		return "cpu"
	}
}
