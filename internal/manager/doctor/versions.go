package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

func privatePython(cfg config.Config, runner execx.Runner) Check {
	if provider := cfg.Provider("python"); provider.Source == host.SourceHost {
		return Check{
			ID:        "private.python",
			Class:     "private",
			Status:    system.StatusOK,
			FixableBy: system.FixIdev,
			Hint:      "host Python in use",
			Detail:    "project toolchain (host) " + provider.Path,
			Version:   provider.Version,
		}
	}
	return privateVersion(runner, "private.python", "Python", cfg.PythonBin(),
		"run idev setup --python", "--version")
}

func privatePymobile(cfg config.Config, runner execx.Runner) Check {
	check := privateVersion(runner, "private.pymobiledevice3", "pymobiledevice3", cfg.PymobileBin(),
		"run idev setup --pymobile", "version")
	if config.IsExec(cfg.PymobileBin()) && !config.IsExec(cfg.PymobilePython()) {
		check.Status = system.StatusMissing
		check.Version = ""
		check.Detail = "expected: " + cfg.PymobileRoot()
	}
	return check
}

func privateVersion(runner execx.Runner, id, label, path, hint string, args ...string) Check {
	check := Check{
		ID:        id,
		Class:     "private",
		Status:    system.StatusMissing,
		FixableBy: system.FixIdev,
		Hint:      hint,
		Critical:  true,
	}
	if !config.IsExec(path) {
		check.Detail = "expected: " + path
		return check
	}
	output, err := runner.Output(execx.Command{Name: path, Args: args})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", path, err)
		return check
	}
	check.Status = system.StatusOK
	check.Detail = path
	check.Version = firstLine(string(output))
	check.Version = strings.TrimPrefix(check.Version, label+" ")
	return check
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(line)
}
