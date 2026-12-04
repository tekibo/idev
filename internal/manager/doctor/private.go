package doctor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/platform/system"
)

func privateChecks(cfg config.Config, projectDir string, runner execx.Runner) []Check {
	sdkInfo := ""
	actool := ""
	if cfg.DarwinSDKReady() {
		sdkInfo = filepath.Join(cfg.SDKRoot(), "info.json")
		if sdk := cfg.SDKPath(); sdk != "" {
			actool = filepath.Join(sdk, "Platforms", "iPhoneOS.platform", "Developer", "usr", "bin", "actool")
		}
	}
	source := Check{
		ID:        "private.source_config",
		Class:     "private",
		Status:    status(cfg.SourcesErr == nil),
		FixableBy: system.FixIdev,
		Hint:      "run idev setup",
		Critical:  true,
	}
	if cfg.SourcesErr != nil {
		source.Detail = cfg.SourcesErr.Error()
	}
	checks := []Check{
		source,
		sourcePinCheck(cfg),
		flowCheck(cfg),
	}
	checks = append(checks, providerChecks(cfg, runner)...)
	checks = append(checks,
		privateTool("private.swift", cfg, "swift", "install the private Swift toolchain"),
		privateTool("private.lsp", cfg, "sourcekit-lsp", "install the private Swift toolchain"),
		privateOptionalFile("private.glibc", filepath.Join(cfg.GlibcRoot(), "usr", "include", "stdio.h"), "run idev setup --swift"),
		nodeCheck(cfg, runner),
		dotnetCheck(cfg, runner),
		rustCheck(cfg, runner),
		shellsCheck(cfg, runner),
		privatePython(cfg, runner),
		privatePymobile(cfg, runner),
		cocoapodsCheck(cfg, runner),
		privateTool("private.rcodesign", cfg, "rcodesign", "install rcodesign"),
		privateTool("private.ipsw", cfg, "ipsw", "install ipsw"),
		privateFile("private.swift_build", cfg.Path("bin", "expo-build-bin"), "install expo-build-bin"),
		privateFile("private.swbbuildservice", cfg.Path("bin", "SWBBuildService"), "install SWBBuildService"),
		privateFile("private.sdk", sdkInfo, "run xtool setup with Xcode.xip"), privateOptionalFile("private.apple_tools", actool, "run idev setup --apple-tools"),
		multiPlatformCheck(cfg),
		flutterCheck(cfg, runner),
		kmpCheck(cfg, runner),
		privateOptionalFile("private.reactnative", cfg.Path("react-native", "tools", "node-darwin.js"), "run idev setup"),
		nativescriptCheck(cfg, runner),
		godotCheck(cfg),
		unityCheck(cfg, projectDir),
	)
	checks = append(checks, tvosChecks(cfg, runner)...)
	if config.IsFile(cfg.Path("bin", "ipad-screen")) {
		checks = append(checks, tailscaleCheck(cfg), ipadScreenCheck(cfg))
	}
	checks = append(checks, xcodeArmChecks(cfg, runner)...)
	checks = append(checks, xcodeToolsChecks(cfg, runner)...)
	checks = append(checks, runtimeChecks(cfg)...)
	checks = append(checks, authChecks(cfg)...)
	return append(checks, projectChecks(cfg, projectDir)...)
}

func ipadScreenCheck(cfg config.Config) Check {
	tool := cfg.Path("apple-tools", "tools", "ipad-screen.sh")
	check := Check{
		ID:        "private.ipad_screen",
		Class:     "private",
		FixableBy: system.FixUser,
		Hint:      "run idev ipad-screen install",
	}
	if !config.IsExec(tool) {
		check.Status = system.StatusMissing
		check.FixableBy = system.FixIdev
		check.Hint = "run idev setup --apple-tools"
		return check
	}
	missing := []string{}
	if !config.IsExec(cfg.PymobileBin()) || !config.IsExec(cfg.PymobilePython()) {
		missing = append(missing, "the private pymobiledevice3 venv is missing: "+cfg.PymobileRoot())
		check.Hint = "run idev setup --pymobile"
	}
	check.Status = system.StatusOK
	if len(missing) > 0 {
		check.Status = system.StatusWarn
		check.Detail = strings.Join(missing, "\n")
	}
	return check
}

func sourcePinCheck(cfg config.Config) Check {
	warnings := config.SourceWarnings(cfg.Sources)
	check := Check{
		ID:        "private.source_pins",
		Class:     "private",
		Status:    status(len(warnings) == 0),
		FixableBy: system.FixIdev,
		Hint:      "run idev config migrate",
	}
	lines := make([]string, 0, len(warnings))
	for _, warning := range warnings {
		lines = append(lines, fmt.Sprintf("%s: %s, required %s (%s)", warning.Field, warning.Current, warning.Required, warning.Reason))
		if warning.Block {
			check.Critical = true
		}
	}
	check.Detail = strings.Join(lines, "\n")
	return check
}
