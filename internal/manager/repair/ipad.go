package repair

import (
	"context"
	"io"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

func ipadAction(ctx context.Context, cfg config.Config, runner execx.Runner) (Action, error) {
	if err := ctx.Err(); err != nil {
		return Action{}, err
	}
	wrapper := cfg.Path("bin", "ipad-screen")
	script := cfg.Path("apple-tools", "tools", "ipad-screen.sh")
	if !config.IsExec(wrapper) || !config.IsExec(script) || !config.IsExec(cfg.PymobilePython()) {
		return skip("ipad-screen", "not installed"), nil
	}
	overrides := map[string]string{
		"IPAD_SCREEN_HOME":   cfg.Home,
		"IPAD_SCREEN_CONFIG": cfg.Path("config", "ipad-screen"),
		"IPAD_SCREEN_STATE":  cfg.Path("state", "ipad-screen"),
		"IPAD_SCREEN_BIN":    wrapper,
		"IPAD_SCREEN_PYTHON": cfg.PymobilePython(),
	}
	err := runner.Run(execx.Command{
		Name: script, Args: []string{"install"}, Env: cfg.SwiftEnvWith(overrides),
		Stdout: io.Discard, Stderr: io.Discard,
	})
	if err != nil {
		return failed("ipad-screen", err), err
	}
	return repaired("ipad-screen", wrapper), nil
}
