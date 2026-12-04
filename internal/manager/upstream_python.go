package manager

import (
	"fmt"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// signedPythonTool runs a helper that imports cryptography from the private venv.
func (a *App) signedPythonTool(name string, args []string) (UpstreamCommand, error) {
	python := filepath.Join(a.Config.PymobileRoot(), "bin", "python")
	if !config.IsExec(python) {
		return UpstreamCommand{}, fmt.Errorf("private pymobiledevice3 venv missing at %s; run idev setup --pymobile", python)
	}
	return a.pythonHelper(python, name, args)
}

func (a *App) pythonTool(name string, args []string) (UpstreamCommand, error) {
	return a.pythonHelper(a.Config.PythonBin(), name, args)
}

func (a *App) pythonHelper(python, name string, args []string) (UpstreamCommand, error) {
	path := a.Config.Path("apple-tools", "tools", name)
	if !config.IsFile(path) {
		return UpstreamCommand{}, fmt.Errorf("%s not found; run idev setup", path)
	}
	if !config.IsExec(python) {
		return UpstreamCommand{}, fmt.Errorf("private Python missing at %s; run idev setup --python", python)
	}
	return UpstreamCommand{Name: python, Args: append([]string{path}, args...), Env: a.Config.SwiftEnv()}, nil
}
