// Package node installs the official Node runtime privately.
package node

import (
	"fmt"
	"path"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec pins one official Node tarball and its checksum list.
type Spec struct {
	Version       string
	Arch          string
	URL           string
	SHA256        string
	ShasumsURL    string
	ShasumsSHA256 string
	TarballName   string
	Cache         string
	Shasums       string
	Root          string
}

// ForArch returns the official Node tarball for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	pin := cfg.Lock.Idev.Node
	if pin.Version == "" {
		return Spec{}, fmt.Errorf("lock: Node version is empty")
	}
	var archive config.ArchivePin
	switch arch {
	case "amd64":
		archive = pin.AMD64
	case "arm64":
		archive = pin.ARM64
	default:
		return Spec{}, fmt.Errorf("unsupported Node architecture %q", arch)
	}
	if archive.URL == "" || archive.SHA256 == "" {
		return Spec{}, fmt.Errorf("lock: Node %s archive is empty", arch)
	}
	if pin.Shasums.URL == "" || pin.Shasums.SHA256 == "" {
		return Spec{}, fmt.Errorf("lock: Node checksum list is empty")
	}
	cache := cfg.Path("cache", "downloads")
	return Spec{
		Version:       pin.Version,
		Arch:          arch,
		URL:           archive.URL,
		SHA256:        archive.SHA256,
		ShasumsURL:    pin.Shasums.URL,
		ShasumsSHA256: pin.Shasums.SHA256,
		TarballName:   path.Base(archive.URL),
		Cache:         cache,
		Shasums:       filepath.Join(cache, "node-v"+pin.Version+"-SHASUMS256.txt"),
		Root:          cfg.NodeRoot(),
	}, nil
}
