package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
	"github.com/tekibo/idev/internal/tools/installers/rust"
)

func rustCheck(cfg config.Config, runner execx.Runner) Check {
	if provider := cfg.Provider("rust"); provider.Source == host.SourceHost {
		return Check{
			ID:        "private.rust",
			Class:     "private",
			Status:    system.StatusOK,
			FixableBy: system.FixIdev,
			Hint:      "host Rust in use",
			Detail:    "project toolchain (host) " + provider.Path,
			Version:   provider.Version,
		}
	}
	status := rust.Inspect(cfg, runner)
	check := Check{
		ID:        "private.rust",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev rust setup",
	}
	if !status.Installed {
		check.Status = system.StatusMissing
		check.Detail = "expected: " + cfg.RustRoot()
		return check
	}
	check.Version = status.Version
	check.Status = system.StatusOK
	check.Detail = fmt.Sprintf("%s; targets: %s", cfg.RustRoot(), strings.Join(status.Targets, ", "))
	switch {
	case !strings.HasPrefix(status.Version, cfg.RustVersion()):
		check.Status = system.StatusWarn
		check.Detail += fmt.Sprintf(" (pinned %s)", cfg.RustVersion())
	case len(status.Missing) > 0:
		check.Status = system.StatusWarn
		check.Detail += "; missing targets: " + strings.Join(status.Missing, ", ")
	}
	return check
}
