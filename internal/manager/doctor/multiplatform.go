package doctor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/system"
)

func multiPlatformCheck(cfg config.Config) Check {
	check := Check{
		ID:        "private.multi_platform",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev sdk build <Xcode.xip> <outdir> --install",
	}
	if cfg.SDKRoot() == "" {
		check.Status = system.StatusMissing
		check.Detail = "no Darwin SDK is registered"
		return check
	}
	problems := make([]string, 0, 3)
	needsBuild := false
	expected := cfg.MultiPlatform().SDKStamp
	if stamp := cfg.SDKStamp(); stamp != expected {
		problems = append(problems, fmt.Sprintf("stamp %q, expected %q; a slim SDK cannot be updated in place", stamp, expected))
		needsBuild = true
	}
	if missing := cfg.SDKMissingPlatforms(); len(missing) > 0 {
		problems = append(problems, "missing platforms: "+strings.Join(missing, ", "))
		needsBuild = true
	}
	if missing := platformsWithoutActool(cfg); len(missing) > 0 {
		problems = append(problems, "actool missing in: "+strings.Join(missing, ", "))
	}
	check.Status = system.StatusOK
	if len(problems) > 0 {
		check.Status = system.StatusWarn
		check.Detail = strings.Join(problems, "\n")
		if !needsBuild {
			check.Hint = "run idev setup --apple-tools"
		}
	}
	return check
}

func platformsWithoutActool(cfg config.Config) []string {
	missing := []string{}
	for _, platform := range cfg.SDKPlatforms() {
		tool := filepath.Join(cfg.SDKPlatformPath(platform), "usr", "bin", "actool")
		if !config.IsExec(tool) {
			missing = append(missing, platform)
		}
	}
	return missing
}
