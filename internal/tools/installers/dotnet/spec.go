// Package dotnet installs the private .NET SDK and iOS workload.
package dotnet

import (
	"fmt"
	"path"

	"github.com/tekibo/idev/internal/platform/config"
)

// Spec pins one private .NET SDK install.
type Spec struct {
	Channel  string
	Version  string
	Arch     string
	URL      string
	SHA256   string
	Tarball  string
	Cache    string
	Root     string
	SDKRoot  string
	Bin      string
	Payload  string
	Workload WorkloadPin
}

// WorkloadPin pins the default iOS workload manifest.
type WorkloadPin struct {
	IOSVersion string
	ManifestID string
	Version    string
	URL        string
	SHA256     string
	SHA512     string
	Source     string
}

// ForArch returns the private .NET SDK pin for one architecture.
func ForArch(cfg config.Config, arch string) (Spec, error) {
	pin := cfg.Lock.Idev.Dotnet
	if pin.Channel == "" || pin.Version == "" {
		return Spec{}, fmt.Errorf("lock: .NET SDK version is empty")
	}
	archive, ok := cfg.DotnetArchive(arch)
	if !ok {
		return Spec{}, fmt.Errorf("unsupported .NET architecture %q", arch)
	}
	if archive.URL == "" || archive.SHA256 == "" {
		return Spec{}, fmt.Errorf("lock: .NET SDK %s archive is empty", arch)
	}
	workload := WorkloadPin{
		IOSVersion: pin.Workload.IOSVersion,
		ManifestID: pin.Workload.ManifestID,
		Version:    pin.Workload.Version,
		URL:        pin.Workload.URL,
		SHA256:     pin.Workload.SHA256,
		SHA512:     pin.Workload.SHA512,
		Source:     pin.Workload.Source,
	}
	return Spec{
		Channel:  pin.Channel,
		Version:  pin.Version,
		Arch:     arch,
		URL:      archive.URL,
		SHA256:   archive.SHA256,
		Tarball:  path.Base(archive.URL),
		Cache:    cfg.DotnetCache(),
		Root:     cfg.DotnetRoot(),
		SDKRoot:  cfg.DotnetSDKRoot(),
		Bin:      cfg.DotnetBin(),
		Payload:  cfg.DotnetPayload(),
		Workload: workload,
	}, nil
}

// MatchesSDK reports whether the pinned workload is the one for the Darwin SDK.
func (w WorkloadPin) MatchesSDK(version string) bool {
	return version == w.IOSVersion
}
