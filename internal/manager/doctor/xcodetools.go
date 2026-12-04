package doctor

import (
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func xcodeToolsChecks(cfg config.Config, runner execx.Runner) []Check {
	return []Check{
		xcodeToolCheck(cfg, runner, "carthage"),
		xcodeToolCheck(cfg, runner, "xcodegen"),
		xcodeToolCheck(cfg, runner, "tuist"),
	}
}

func xcodeToolCheck(cfg config.Config, runner execx.Runner, name string) Check {
	pin := cfg.XcodeToolPin(name)
	tool := filepath.Join(cfg.XcodeToolsBin(), name)
	check := Check{
		ID: "private." + name, Class: "private",
		Status: system.StatusMissing, FixableBy: system.FixIdev,
		Hint: "run idev setup --xcode-tools",
	}
	if !config.IsExec(tool) {
		check.Detail = "expected: " + tool
		return check
	}
	output, err := runner.Output(execx.Command{
		Name: tool, Args: []string{"version"}, Env: cfg.XcodeToolsEnv(),
	})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = err.Error()
		return check
	}
	check.Status = system.StatusOK
	check.Version = firstLine(string(output))
	check.Detail = tool
	if pin.Version != "" && !strings.Contains(string(output), pin.Version) {
		check.Status = system.StatusWarn
		check.Detail += "; expected " + pin.Version
	}
	return check
}
