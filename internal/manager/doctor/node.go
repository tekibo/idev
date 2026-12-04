package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

func nodeCheck(cfg config.Config, runner execx.Runner) Check {
	if provider := cfg.Provider("node"); provider.Source == host.SourceHost {
		return Check{
			ID: "private.node", Class: "private", Status: system.StatusOK,
			FixableBy: system.FixIdev, Hint: "host Node in use",
			Detail: "project toolchain (host) " + provider.Path, Version: provider.Version,
		}
	}
	path := cfg.NodeBin()
	check := Check{
		ID:        "private.node",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --node",
		Critical:  true,
	}
	if !config.IsExec(path) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + path
		return check
	}
	output, err := runner.Output(execx.Command{Name: path, Args: []string{"--version"}})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", path, err)
		return check
	}
	actual := strings.TrimSpace(string(output))
	check.Version = strings.Split(actual, "\n")[0]
	check.Detail = path
	expected := "v" + strings.TrimPrefix(cfg.NodeVersion(), "v")
	if cfg.NodeVersion() != "" && check.Version != expected {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("private Node at %s is %s; expected %s", path, check.Version, expected)
		return check
	}
	check.Status = system.StatusOK
	return check
}
