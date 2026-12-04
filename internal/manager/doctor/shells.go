package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
	"github.com/tekibo/idev/internal/tools/installers/shells"
)

func shellsCheck(cfg config.Config, runner execx.Runner) Check {
	status := shells.Inspect(cfg, runner)
	check := Check{
		ID: "private.shells", Class: "private", FixableBy: system.FixIdev,
		Hint: "run idev setup --flow shells",
	}
	if status.Installed {
		check.Status = system.StatusOK
		check.Detail = status.Prefix
		parts := []string{}
		for _, name := range []string{"capacitor", "cordova"} {
			parts = append(parts, fmt.Sprintf("%s %s", name, status.CLIs[name]))
		}
		check.Version = strings.Join(parts, ", ")
		return check
	}
	check.Status = system.StatusWarn
	check.Detail = status.Detail
	if !config.IsExec(cfg.NodeBin()) {
		check.Hint = "run idev setup --node"
	}
	return check
}
