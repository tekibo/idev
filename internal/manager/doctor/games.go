package doctor

import (
	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/system"
	"github.com/tekibo/idev/internal/tools/installers/godot"
	"github.com/tekibo/idev/internal/tools/installers/unity"
)

func godotCheck(cfg config.Config) Check {
	if provider := cfg.Provider("godot"); provider.Source == "host" {
		return Check{ID: "private.godot", Class: "private", Status: system.StatusOK,
			FixableBy: system.FixHost, Version: provider.Version,
			Detail: "project toolchain (host) " + provider.Path, Hint: "use the host editor or idev --private setup --games"}
	}
	status := godot.Inspect(cfg)
	check := Check{
		ID:        "private.godot",
		Class:     "private",
		Status:    system.StatusOK,
		FixableBy: system.FixIdev,
		Version:   status.Version,
		Detail:    status.Editor,
		Hint:      "run idev godot setup",
	}
	if !status.Installed {
		check.Status = system.StatusMissing
		check.Detail = "expected: " + status.Editor
		return check
	}
	if !status.IOSTemplate {
		check.Status = system.StatusWarn
		check.Detail += "; missing the iOS export template at " + status.Templates
	}
	if status.PinMismatch {
		check.Status = system.StatusWarn
		check.Detail += "; installed version differs from the pin " + cfg.GodotVersion()
	}
	return check
}

func unityCheck(cfg config.Config, projectDir string) Check {
	status := unity.Inspect(cfg, projectDir)
	check := Check{
		ID:        "private.unity",
		Class:     "private",
		Status:    system.StatusOK,
		FixableBy: system.FixUser,
		Version:   status.ProjectVersion,
		Detail:    "project toolchain (host) " + status.Editor,
		Hint:      "install Unity externally and set UNITY_EDITOR",
	}
	if !status.Installed {
		check.Status = system.StatusMissing
		check.Detail = "external editor not found (UNITY_EDITOR, or " + status.Home + "/Unity/Hub/Editor/<version>)"
		return check
	}
	if !status.IOSSupport {
		check.Status = system.StatusWarn
		check.Detail += "; no iOS Build Support"
	}
	return check
}
