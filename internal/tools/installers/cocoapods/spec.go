// Package cocoapods installs the portable Ruby and pinned CocoaPods layer.
package cocoapods

import (
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/host"
)

// Spec is the private CocoaPods layer install plan.
type Spec struct {
	Version     string
	RubyVersion string
	Arch        string
	URL         string
	SHA256      string
	Root        string
	RubyRoot    string
	GemRoot     string
	Bin         string
	Link        string
	Cache       string
	Hooks       string
	Shims       string
	UseHost     bool
	HostRuby    string
	HostGem     string
}

// NewSpec returns the private layer paths and the portable Ruby pin.
func NewSpec(cfg config.Config) Spec {
	pin := cfg.Lock.Idev.Ruby
	spec := Spec{
		Version:     cfg.Lock.Idev.Cocoapods,
		RubyVersion: pin.Version,
		Arch:        runtime.GOARCH,
		Root:        cfg.CocoaPodsRoot(),
		RubyRoot:    cfg.RubyRoot(),
		GemRoot:     cfg.GemRoot(),
		Bin:         cfg.PodBin(),
		Link:        cfg.PodLink(),
		Cache:       cfg.Path("cache", "downloads"),
		Hooks:       cfg.CocoaPodsHooks(),
		Shims:       cfg.CocoaPodsShims(),
	}
	if provider := cfg.Provider("ruby"); provider.Source == host.SourceHost {
		spec.UseHost = true
		spec.HostRuby = provider.Path
		spec.HostGem = filepath.Join(filepath.Dir(provider.Path), "gem")
		spec.RubyVersion = provider.Version
	}
	switch runtime.GOARCH {
	case "amd64":
		spec.URL, spec.SHA256 = pin.AMD64.URL, pin.AMD64.SHA256
	case "arm64":
		spec.URL, spec.SHA256 = pin.ARM64.URL, pin.ARM64.SHA256
	}
	return spec
}

func (s Spec) validateRuby() error {
	if s.UseHost {
		if s.HostRuby == "" || s.HostGem == "" {
			return fmt.Errorf("%w: host Ruby is incomplete", ErrRubyPinMissing)
		}
		return nil
	}
	if s.RubyVersion == "" || s.URL == "" || s.SHA256 == "" {
		return fmt.Errorf("%w: %s", ErrRubyPinMissing, s.Arch)
	}
	return nil
}
