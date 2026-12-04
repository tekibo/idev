// Package swift installs the official Swift toolchain privately.
package swift

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/release"
)

// Spec pins one official Swift tarball, its compat library set, and the
// private glibc development sysroot.
type Spec struct {
	Version    string
	Arch       string
	URL        string
	SHA256     string
	Root       string
	Cache      string
	CompatRoot string
	Compat     release.Component
	GlibcRoot  string
	Glibc      release.Component
}

// ForArch returns the official tarball for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	sources := cfg.Sources.Swift
	if sources.Version == "" {
		return Spec{}, fmt.Errorf("source config: Swift version is empty")
	}
	var archive config.SwiftArchive
	switch arch {
	case "amd64":
		archive = sources.AMD64
	case "arm64":
		archive = sources.ARM64
	default:
		return Spec{}, fmt.Errorf("unsupported Swift architecture %q", arch)
	}
	if archive.URL == "" || archive.SHA256 == "" {
		return Spec{}, fmt.Errorf("source config: Swift %s archive is empty", arch)
	}
	manifest, err := release.Load(cfg.Sources.Release.Manifest)
	if err != nil {
		return Spec{}, err
	}
	compat, ok := manifest.Components["swift-compat-"+arch]
	if !ok {
		return Spec{}, fmt.Errorf("release: swift-compat-%s is missing; publish it with the Swift tarball", arch)
	}
	glibc, ok := manifest.Components["glibc-dev-"+arch]
	if !ok {
		return Spec{}, fmt.Errorf("release: glibc-dev-%s is missing; publish it with the Swift tarball", arch)
	}
	spec := Spec{
		Version:    sources.Version,
		Arch:       arch,
		URL:        archive.URL,
		SHA256:     archive.SHA256,
		Root:       cfg.SwiftRoot(),
		Cache:      cfg.Path("cache", "downloads", "swift-"+sources.Version+"-"+arch+".tar.gz"),
		CompatRoot: cfg.Path("lib", "compat"),
		Compat:     compat,
		GlibcRoot:  cfg.GlibcRoot(),
		Glibc:      glibc,
	}
	return spec, nil
}
