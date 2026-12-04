package doctor

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func cocoapodsCheck(cfg config.Config) Check {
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
		check.Detail = "private Ruby or pod wrapper is missing"
		return check
	}
	rubyVersion, err := toolVersion(ruby)
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", ruby, err)
		return check
	}
	podVersion, err := toolVersion(pod)
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = fmt.Sprintf("%s: %v", pod, err)
		return check
	}
	check.Status = system.StatusOK
	check.Detail = fmt.Sprintf("Ruby %s, CocoaPods %s", rubyVersion, podVersion)
	if rubyVersion != cfg.Lock.Idev.Ruby.Version || podVersion != cfg.Lock.Idev.Cocoapods {
		check.Status = system.StatusWarn
		check.Detail += fmt.Sprintf(" (pinned Ruby %s, CocoaPods %s)", cfg.Lock.Idev.Ruby.Version, cfg.Lock.Idev.Cocoapods)
	}
	return check
}

func toolVersion(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	output, err := (execx.Exec{}).OutputContext(ctx, execx.Command{Name: path, Args: []string{"--version"}})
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
