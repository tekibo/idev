package doctor

import (
	"fmt"

	"github.com/tekibo/idev/internal/manager/core"
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

var providerIDs = []string{"node", "python", "ruby", "runtime", "rust", "dotnet", "lsp", "swift", "godot"}

func providerPrivateVersion(cfg config.Config, id string) string {
	key := map[string]string{"rust": "rust-toolchain", "dotnet": "dotnet-toolchain", "godot": "godot-toolchain"}[id]
	if key == "" {
		key = id
	}
	versions, err := core.LoadComponents(cfg.Home)
	if err != nil {
		return ""
	}
	return versions[key]
}

func privateProviderPath(cfg config.Config, id string) string {
	switch id {
	case "node":
		return cfg.NodeBin()
	case "python":
		return cfg.PythonBin()
	case "ruby":
		return cfg.RubyBin()
	case "runtime":
		return cfg.RuntimeRoot()
	case "rust":
		return cfg.RustcBin()
	case "dotnet":
		return cfg.DotnetBin()
	case "lsp":
		return cfg.Path("bin", "sourcekit-lsp")
	case "swift":
		return cfg.Path("bin", "swift")
	case "godot":
		return cfg.GodotHostEditor()
	}
	return ""
}

func providerChecks(cfg config.Config, runner execx.Runner) []Check {
	probed := host.Decide(runner, cfg.Home)
	privateState := host.PrivateState()
	checks := make([]Check, 0, len(providerIDs))
	for _, id := range providerIDs {
		var provider host.Provider
		if cfg.PrivateMode() {
			provider = privateState.Get(id)
		} else if stored, ok := cfg.Providers.Providers[id]; ok && stored.Source != "" {
			provider = stored
		} else {
			provider = probed.Get(id)
		}
		check := Check{
			ID:        "provider." + id,
			Class:     "private",
			Status:    system.StatusOK,
			FixableBy: system.FixIdev,
			Detail:    provider.Detail,
		}
		if provider.Detail == "" {
			check.Detail = fmt.Sprintf("%s provider", provider.Source)
		}
		if provider.Source == host.SourceHost {
			check.Version = provider.Version
			check.Detail = provider.Detail
		} else {
			path := privateProviderPath(cfg, id)
			if path != "" {
				check.Detail = "private " + path
				if version := providerPrivateVersion(cfg, id); version != "" {
					check.Version = version
				}
				if provider.Detail != "" {
					check.Detail += "; " + provider.Detail
				}
				if id != "runtime" && !config.IsExec(path) {
					check.Status = system.StatusMissing
					check.Hint = "run idev setup"
				}
			}
		}
		checks = append(checks, check)
	}
	return checks
}
