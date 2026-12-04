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

// flutterCheck reports the Flutter payload, the external Flutter SDK, and the
// shared layers a pod-only plugin needs. idev never installs the Flutter SDK
// itself; build-time refusal names it when it is absent.
func flutterCheck(cfg config.Config, runner execx.Runner) Check {
	check := Check{
		ID:        "private.flutter",
		Class:     "private",
		FixableBy: system.FixIdev,
		Hint:      "run idev setup --flow flutter",
	}
	setup := cfg.Path("flutter", "setup.sh")
	if !config.IsExec(setup) {
		check.Status = system.StatusMissing
		check.Detail = "expected " + setup
		return check
	}
	check.Status = system.StatusOK
	check.Detail = setup
	problems := []string{}
	if !config.IsExec(cfg.PodLink()) {
		problems = append(problems, "the shared CocoaPods layer is missing at "+cfg.PodLink()+
			": run idev setup --cocoapods (pod-only plugins)")
	}
	if !config.IsExec(cfg.XcodeXcbuildBin()) {
		problems = append(problems, "the xcode arm is missing at "+cfg.XcodeXcbuildBin()+
			": run idev setup --xcode (pod-only plugins)")
	}
	flutter := flutterPath(cfg, runner)
	if flutter == "" {
		check.Status = system.StatusWarn
		check.FixableBy = system.FixUser
		check.Hint = "install the Flutter SDK and put flutter on PATH, or set FLUTTER; idev does not bundle it"
		problems = append(problems, "no Flutter SDK found on PATH or in FLUTTER")
	} else {
		check.Version = flutterVersion(flutter)
		check.Detail = "project toolchain (host) " + flutter + "; payload " + setup
	}
	if len(problems) > 0 {
		if check.Status == system.StatusOK {
			check.Status = system.StatusWarn
		}
		check.Detail = strings.Join(problems, "\n")
	}
	return check
}

// flutterPath resolves flutter through the manager environment's PATH.
func flutterPath(cfg config.Config, runner execx.Runner) string {
	if value := os.Getenv("FLUTTER"); value != "" && config.IsExec(value) {
		return value
	}
	output, err := runner.Output(execx.Command{
		Name: "sh",
		Args: []string{"-c", `command -v flutter 2>/dev/null || true`},
		Env:  cfg.SwiftEnv(),
	})
	if err != nil {
		return ""
	}
	path := strings.TrimSpace(string(output))
	if !config.IsExec(path) {
		return ""
	}
	return path
}

// flutterVersion reads the SDK's version file without running flutter (a first
// run can fetch the Dart SDK from the network).
func flutterVersion(flutter string) string {
	root := filepath.Dir(filepath.Dir(flutter))
	if data, err := os.ReadFile(filepath.Join(root, "version")); err == nil {
		if text := strings.TrimSpace(string(data)); text != "" {
			return "Flutter " + text
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "bin", "cache", "flutter.version.json"))
	if err != nil {
		return ""
	}
	var version struct {
		FrameworkVersion string `json:"frameworkVersion"`
	}
	if json.Unmarshal(data, &version) == nil && version.FrameworkVersion != "" {
		return "Flutter " + version.FrameworkVersion
	}
	return ""
}
