package node

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// InstallHost links an adequate host Node into the private layout. No
// interpreter is downloaded; the module trees stay project/private as before.
func InstallHost(cfg config.Config, path, version string) (Result, error) {
	bin := cfg.NodeBinDir()
	if err := os.MkdirAll(bin, 0755); err != nil {
		return Result{}, err
	}
	targets := map[string]string{"node": path}
	for _, name := range []string{"npm", "npx"} {
		target := filepath.Join(filepath.Dir(path), name)
		if _, err := os.Stat(target); err != nil {
			target, err = execx.LookPath(name)
			if err != nil {
				continue
			}
		}
		targets[name] = target
	}
	for name, target := range targets {
		link := filepath.Join(bin, name)
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			return Result{}, err
		}
	}
	return Result{Version: version, Root: cfg.NodeRoot(), Already: true}, nil
}
