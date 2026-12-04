package doctor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func xcodeArmChecks(cfg config.Config, runner execx.Runner) []Check {
	return []Check{xcodeArmCheck(cfg, runner), xcodeSDKViewCheck(cfg), xcodePackagingCheck(cfg)}
}

func xcodeArmCheck(cfg config.Config, runner execx.Runner) Check {
	check := Check{
		ID: "private.xcode_arm", Class: "private",
		Status: system.StatusMissing, FixableBy: system.FixIdev,
		Hint: "run idev setup --xcode",
	}
	if !config.IsExec(cfg.XcodeBuildBin()) {
		check.Detail = "expected: " + cfg.XcodeBuildBin()
		return check
	}
	missing := []string{}
	for _, path := range []string{cfg.XcodeXcbuildBin(), filepath.Join(cfg.XcodeBin(), "build-project")} {
		if !config.IsExec(path) {
			missing = append(missing, filepath.Base(path))
		}
	}
	output, err := runner.Output(execx.Command{Name: cfg.XcodeSweetpad(), Args: []string{"--version"}, Env: cfg.BaseEnv()})
	if err != nil {
		check.Status = system.StatusWarn
		check.Detail = err.Error()
		return check
	}
	check.Status = system.StatusOK
	check.Version = strings.TrimPrefix(firstLine(string(output)), "sweetpad ")
	check.Detail = cfg.XcodeBuildBin()
	if len(missing) > 0 {
		check.Status = system.StatusWarn
		check.Detail += "; missing: " + strings.Join(missing, ", ")
	}
	return check
}

func xcodeSDKViewCheck(cfg config.Config) Check {
	check := Check{
		ID: "private.xcode_sdk_view", Class: "private",
		Status: system.StatusMissing, FixableBy: system.FixIdev,
		Hint: "run idev setup --xcode",
	}
	view := cfg.XcodeSDKView()
	if !config.IsFile(filepath.Join(view, "info.json")) {
		check.Detail = "expected: " + view
		return check
	}
	check.Status = system.StatusOK
	check.Detail = view
	if source := viewSource(cfg.XcodeSDKViewStamp()); source != "" {
		check.Detail += " (from " + source + ")"
	}
	missing := []string{}
	for _, path := range []string{
		filepath.Join(view, "version.plist"),
		filepath.Join(view, "Developer", "usr", "bin", "xcodebuild"),
	} {
		if !config.IsFile(path) {
			missing = append(missing, strings.TrimPrefix(path, view+string(os.PathSeparator)))
		}
	}
	if len(missing) > 0 {
		check.Status = system.StatusWarn
		check.Detail += "; missing: " + strings.Join(missing, ", ")
	}
	return check
}

func viewSource(stamp string) string {
	data, err := os.ReadFile(stamp)
	if err != nil {
		return ""
	}
	var record struct {
		Source string `json:"source"`
	}
	if json.Unmarshal(data, &record) != nil {
		return ""
	}
	return record.Source
}
