package doctor

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/system"
)

// xcodePackagingCheck reports the arm's archive, exportArchive and
// xcframework tools next to the arm itself.
func xcodePackagingCheck(cfg config.Config) Check {
	check := Check{
		ID: "private.xcode_packaging", Class: "private",
		Status: system.StatusOK, FixableBy: system.FixIdev,
		Hint: "run idev setup --xcode",
	}
	if !config.IsExec(cfg.XcodeBuildBin()) {
		check.Status = system.StatusMissing
		check.Detail = "expected: " + cfg.XcodeBuildBin()
		return check
	}
	packager := filepath.Join(cfg.XcodePayload(), "tools", "xcframework.py")
	check.Status = system.StatusOK
	check.Detail = "archive/exportArchive: " + cfg.XcodeBuildBin()
	if config.IsFile(packager) {
		check.Detail += "; xcframework: " + packager
		return check
	}
	check.Status = system.StatusWarn
	check.Detail += "; missing tools/xcframework.py"
	return check
}
