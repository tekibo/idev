package config

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/host"
)

// ProviderStatePath returns the persisted provider selection.
func (c Config) ProviderStatePath() string {
	return filepath.Join(c.Home, "config", "providers.json")
}

// PrivateMode reports whether the global --private override is active.
func (c Config) PrivateMode() bool {
	return os.Getenv("IDEV_PRIVATE") == "1"
}

// Provider returns the selected provider for a component. A host path that
// disappeared falls back to the private provider instead of failing closed.
func (c Config) Provider(id string) host.Provider {
	if c.PrivateMode() {
		return host.Provider{Source: host.SourcePrivate, Detail: "forced by --private"}
	}
	provider := c.Providers.Get(id)
	if provider.Source == host.SourceHost && provider.Path != "" && !IsExec(provider.Path) {
		return host.Provider{Source: host.SourcePrivate, Detail: "host tool disappeared: " + provider.Path}
	}
	return provider
}

// HostProvider reports whether a component uses host tools.
func (c Config) HostProvider(id string) bool {
	return c.Provider(id).Source == host.SourceHost
}
