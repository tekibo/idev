package next

import (
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/project"
	"github.com/tekibo/idev/internal/tools/installers/shells"
)

func flowsStep(cfg config.Config, info project.Info) Step {
	flows, err := config.LoadFlows(cfg.Home)
	if err != nil {
		return Step{ID: "flows", Label: "Flows", Detail: err.Error(), Command: "idev setup --flow <name>"}
	}
	if len(flows.Flows) == 0 {
		flow := flowFor(info.Kind)
		if flow == "" {
			return Step{ID: "flows", Label: "Flows", Done: true, Detail: "no optional flow needed"}
		}
		if flowInstalled(cfg, flow) {
			return Step{ID: "flows", Label: "Flows", Done: true, Detail: flow + " arm installed"}
		}
		command := "idev setup --flow " + flow
		if flow == "rust" {
			command = "idev rust setup"
		}
		return Step{ID: "flows", Label: "Flows", Detail: "no flow selected", Command: command}
	}
	missing := []string{}
	for _, flow := range flows.Flows {
		if !flowInstalled(cfg, flow) {
			missing = append(missing, flow)
		}
	}
	if len(missing) == 0 {
		return Step{ID: "flows", Label: "Flows", Done: true, Detail: strings.Join(flows.Flows, ", ")}
	}
	return Step{
		ID:      "flows",
		Label:   "Flows",
		Detail:  "missing: " + strings.Join(missing, ", "),
		Command: "idev setup --flow " + strings.Join(flows.Flows, " "),
	}
}

func flowFor(kind project.Kind) string {
	switch kind {
	case project.Expo, project.ReactNative:
		return "reactnative"
	case project.NativeScript:
		return "nativescript"
	case project.Flutter:
		return "flutter"
	case project.KMP:
		return "kmp"
	case project.Dotnet:
		return "dotnet"
	case project.Rust:
		return "rust"
	case project.Godot, project.Unity:
		return "games"
	case project.Capacitor, project.Cordova:
		return "shells"
	}
	return ""
}

func flowInstalled(cfg config.Config, flow string) bool {
	switch flow {
	case "flutter":
		return config.IsFile(cfg.Path("flutter", "setup.sh"))
	case "kmp":
		return config.IsFile(cfg.Path("kmp", "build-framework.sh"))
	case "reactnative":
		return config.IsFile(cfg.Path("react-native", "tools", "node-darwin.js"))
	case "dotnet":
		if cfg.HostProvider("dotnet") {
			return config.IsExec(cfg.DotnetBin()) && config.IsFile(filepath.Join(cfg.DotnetRoot(), "linuxhost", "LinuxHostHook.dll"))
		}
		return config.IsExec(cfg.DotnetBin()) && config.IsFile(cfg.DotnetWorkloadFile())
	case "rust":
		return config.IsFile(cfg.Path("rust", "payload", "build.py")) && config.IsExec(cfg.RustcBin()) &&
			cfg.RustTargetsInstalled()
	case "nativescript":
		return config.IsFile(cfg.NativescriptScript("prepare.sh"))
	case "games":
		return config.IsFile(cfg.Path("games", "payload", "godot", "export.sh")) &&
			config.IsFile(cfg.Path("games", "payload", "unity", "export.sh")) &&
			config.IsExec(cfg.GodotHostEditor())
	case "shells":
		return config.IsFile(cfg.ShellLock()) &&
			config.IsFile(shells.CapacitorBin(cfg)) && config.IsFile(shells.CordovaBin(cfg))
	}
	return true
}
