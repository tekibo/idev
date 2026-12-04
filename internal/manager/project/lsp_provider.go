package project

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/host"
)

func lspTarget(cfg config.Config) (string, []string, error) {
	provider := cfg.Provider("lsp")
	path := cfg.Path("bin", "sourcekit-lsp")
	env := cfg.SwiftBuildEnv()
	if provider.Source == host.SourceHost {
		path = provider.Path
		env = config.EnvWith(map[string]string{"IDEV_HOME": cfg.Home})
	}
	if !config.IsExec(path) {
		return "", nil, fmt.Errorf("sourcekit-lsp not found at %s; run idev setup --swift or set a host Swift toolchain", path)
	}
	return path, env, nil
}
