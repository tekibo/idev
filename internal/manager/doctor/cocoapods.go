package doctor

import (
	"fmt"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/host"
	"github.com/tekibo/idev/internal/platform/system"
)

func cocoapodsCheck(cfg config.Config, runner execx.Runner) Check {
	check := Check{
		ID:        "private.pod",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --cocoapods",
		Critical:  true,
	}
	ruby, pod := cfg.RubyBin(), cfg.PodLink()
	if !config.IsExec(ruby) || !config.IsExec(pod) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + ruby + " and " + pod
		return check
	}
	rubyVersion, err := toolVersion(runner, ruby)
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", ruby, err)
		return check
	}
	podVersion, err := toolVersion(runner, pod)
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", pod, err)
		return check
	}
	check.Status = system.StatusOK
	check.Version = fmt.Sprintf("Ruby %s, pod %s", rubyVersion, podVersion)
	check.Detail = fmt.Sprintf("%s, %s", ruby, pod)
	if cfg.Provider("ruby").Source != host.SourceHost &&
		(rubyVersion != cfg.Lock.Idev.Ruby.Version || podVersion != cfg.Lock.Idev.Cocoapods) {
		check.Status = system.StatusWarn
		check.Detail += fmt.Sprintf(" (pinned Ruby %s, CocoaPods %s)", cfg.Lock.Idev.Ruby.Version, cfg.Lock.Idev.Cocoapods)
	}
	return check
}

func toolVersion(runner execx.Runner, path string) (string, error) {
	output, err := runner.Output(execx.Command{Name: path, Args: []string{"--version"}})
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(output))
	if len(fields) == 0 {
		return "", fmt.Errorf("no version output")
	}
	if fields[0] == "ruby" && len(fields) > 1 {
		return fields[1], nil
	}
	return fields[0], nil
}
