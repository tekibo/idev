package python

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// InstallHost links an adequate host interpreter into the private layout so
// payload scripts keep one stable path. The venv and helpers stay private.
func InstallHost(cfg config.Config, path, version string) (Result, error) {
	bin := cfg.PythonBinDir()
	if err := os.MkdirAll(bin, 0755); err != nil {
		return Result{}, err
	}
	for name, target := range map[string]string{
		"python3": path,
		"python":  path,
	} {
		link := filepath.Join(bin, name)
		_ = os.Remove(link)
		if err := os.Symlink(target, link); err != nil {
			return Result{}, err
		}
	}
	for _, link := range []string{cfg.PythonLink(), cfg.PythonAlias()} {
		if err := os.MkdirAll(filepath.Dir(link), 0755); err != nil {
			return Result{}, err
		}
		_ = os.Remove(link)
		if err := os.Symlink(path, link); err != nil {
			return Result{}, err
		}
	}
	return Result{Version: version, Root: cfg.PythonRoot(), Bin: cfg.PythonBin(),
		Link: cfg.PythonLink(), Already: true}, nil
}
