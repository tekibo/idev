package manager

import (
	"fmt"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
)

// DotnetCommand returns the .NET arm build script command.
func (a *App) DotnetCommand(args []string) (UpstreamCommand, error) {
	script := a.Config.Path("dotnet", "payload", "build.sh")
	if !config.IsExec(script) {
		return UpstreamCommand{}, fmt.Errorf("%s not found; run idev setup --flow dotnet", script)
	}
	return UpstreamCommand{Name: script, Args: args, Env: a.Config.DotnetEnv()}, nil
}

// DotnetPreview renders the .NET arm build command without running it.
func (a *App) DotnetPreview(args []string) string {
	script := a.Config.Path("dotnet", "payload", "build.sh")
	command := execx.Command{Name: script, Args: args}
	return command.Preview()
}
