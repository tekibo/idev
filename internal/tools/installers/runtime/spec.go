// Package runtime installs the pinned prebuilt native runtime.
package runtime

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec is the pinned runtime install plan.
type Spec struct {
	Base       string
	Arch       string
	Root       string
	RootFS     string
	Bin        string
	GitCore    string
	Loader     string
	LoaderRel  string
	Packages   []config.RuntimePackage
	Components map[string]config.RuntimeComponent
	Cache      string
}

// NewSpec returns the runtime plan for this host.
func NewSpec(cfg config.Config) (Spec, error) {
	arch := cfg.RuntimePackageArch()
	if arch == "" {
		return Spec{}, fmt.Errorf("runtime: unsupported host architecture")
	}
	pinned, ok := cfg.Lock.Runtime.Arch[arch]
	if !ok {
		return Spec{}, fmt.Errorf("runtime: no pinned package set for %s", arch)
	}
	if len(pinned.Packages) == 0 || pinned.Loader == "" {
		return Spec{}, fmt.Errorf("runtime: %s package set is empty", arch)
	}
	return Spec{
		Base:       cfg.Lock.Runtime.Base,
		Arch:       arch,
		Root:       cfg.RuntimeRoot(),
		RootFS:     cfg.RuntimeRootFS(),
		Bin:        cfg.RuntimeBin(),
		GitCore:    cfg.RuntimeGitCore(),
		Loader:     filepath.Join(cfg.RuntimeRootFS(), filepath.FromSlash(pinned.Loader)),
		LoaderRel:  pinned.Loader,
		Packages:   pinned.Packages,
		Components: cfg.Lock.Runtime.Components,
		Cache:      cfg.Path("cache", "runtime", arch),
	}, nil
}

// ComponentBins returns the wrapper names and their real paths.
func (s Spec) ComponentBins() map[string]string {
	bins := map[string]string{}
	for _, name := range []string{"git", "openssl", "usbmuxd"} {
		component, ok := s.Components[name]
		if !ok {
			continue
		}
		for _, bin := range component.Bins {
			bins[bin] = s.realPath(bin)
		}
	}
	if component, ok := s.Components["helpers"]; ok {
		for _, bin := range component.Bins {
			bins[bin] = s.realPath(bin)
		}
	}
	if component, ok := s.Components["libimobiledevice"]; ok {
		for _, bin := range component.Bins {
			bins[bin] = s.realPath(bin)
		}
	}
	return bins
}

func (s Spec) realPath(name string) string {
	switch name {
	case "usbmuxd":
		return filepath.Join(s.RootFS, "usr", "sbin", name)
	case "git", "openssl", "zip", "unzip", "rsync", "make", "file", "jq":
		return filepath.Join(s.RootFS, "usr", "bin", name)
	default:
		return filepath.Join(s.RootFS, "usr", "bin", name)
	}
}
