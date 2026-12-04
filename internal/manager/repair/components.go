package repair

import (
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/tools/installers/cocoapods"
	"github.com/tekibo/idev/internal/tools/installers/pymobile"
	"github.com/tekibo/idev/internal/tools/installers/python"
	"github.com/tekibo/idev/internal/tools/installers/runtime"
	"github.com/tekibo/idev/internal/tools/installers/swift"
)

func swiftRepair(cfg config.Config) (Action, error) {
	if !config.IsExec(filepath.Join(cfg.SwiftBin(), "swift")) {
		return skip("swift", "not installed"), nil
	}
	if err := swift.InstallLinks(cfg); err != nil {
		return failed("swift", err), err
	}
	return repaired("swift", cfg.Path("bin")), nil
}

func pythonRepair(cfg config.Config) (Action, error) {
	installed, err := python.RepairLinks(cfg)
	if err != nil {
		return failed("python", err), err
	}
	if !installed {
		return skip("python", "not installed"), nil
	}
	return repaired("python", cfg.Path("bin")), nil
}

func pymobileRepair(cfg config.Config, oldRoots []string) (Action, error) {
	installed, err := pymobile.RepairLink(cfg)
	if err != nil {
		return failed("pymobiledevice3", err), err
	}
	if !installed {
		return skip("pymobiledevice3", "not installed"), nil
	}
	if _, err := repairVenv(cfg, oldRoots); err != nil {
		return failed("pymobiledevice3", err), err
	}
	return repaired("pymobiledevice3", cfg.PymobileRoot()), nil
}

func runtimeRepair(cfg config.Config) (Action, error) {
	installed, err := runtime.RepairLinks(cfg)
	if err != nil {
		return failed("runtime", err), err
	}
	if !installed {
		return skip("runtime", "not installed"), nil
	}
	return repaired("runtime", cfg.RuntimeBin()), nil
}

func cocoapodsAction(cfg config.Config) (Action, error) {
	installed, err := cocoapods.RepairWrapper(cfg)
	if err != nil {
		return failed("cocoapods", err), err
	}
	if !installed {
		return skip("cocoapods", "not installed"), nil
	}
	return repaired("cocoapods", cfg.PodLink()), nil
}
