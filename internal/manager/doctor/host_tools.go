package doctor

import (
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

func hostToolChecks(cfg config.Config, runner execx.Runner) []Check {
	checks := []Check{}
	tools := host.ProbeAll(runner, cfg.Home)
	for _, spec := range host.Specs() {
		tool := tools[spec.Name]
		check := Check{
			ID:        "host." + spec.Name,
			Class:     system.ClassHost,
			FixableBy: system.FixHost,
		}
		switch {
		case !tool.Found:
			check.Status = system.StatusMissing
			check.Detail = "not found on PATH"
		case !tool.Adequate:
			check.Status = system.StatusWarn
			check.Detail = tool.Path + ": " + tool.Version
			if tool.Minimum != "" {
				check.Detail += " (needs " + tool.Minimum + "+)"
			}
		default:
			check.Status = system.StatusOK
			check.Detail = tool.Path
			if tool.Manager != "" {
				check.Detail += " (" + tool.Manager + ")"
			}
			check.Version = tool.Version
		}
		checks = append(checks, check)
	}
	return checks
}
