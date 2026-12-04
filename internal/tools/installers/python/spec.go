// Package python installs the private portable CPython runtime.
package python

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec pins one portable Python archive.
type Spec struct {
	Version string
	Arch    string
	URL     string
	SHA256  string
	Root    string
	Bin     string
	Link    string
	Alias   string
	Cache   string
}

// ForArch returns the pinned archive for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	archive, ok := cfg.PythonArchive(arch)
	if !ok {
		return Spec{}, fmt.Errorf("%w: %s", ErrArch, arch)
	}
	if cfg.Lock.Idev.Python.Version == "" || archive.URL == "" || archive.SHA256 == "" {
		return Spec{}, ErrPinMissing
	}
	return Spec{
		Version: cfg.Lock.Idev.Python.Version,
		Arch:    arch,
		URL:     archive.URL,
		SHA256:  archive.SHA256,
		Root:    cfg.PythonRoot(),
		Bin:     cfg.PythonBin(),
		Link:    cfg.PythonLink(),
		Alias:   cfg.PythonAlias(),
		Cache:   cfg.PythonCache(),
	}, nil
}
