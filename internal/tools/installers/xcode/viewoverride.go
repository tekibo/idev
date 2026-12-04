package xcode

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tekibo/idev/internal/platform/config"
	"github.com/tekibo/idev/internal/platform/execx"
	"github.com/tekibo/idev/internal/tools/installers/installutil"
)

func overrideView(cfg config.Config, source, view string) error {
	if err := copyVersion(source, view); err != nil {
		return err
	}
	developerBin := filepath.Join(view, "Developer", "usr", "bin")
	if err := os.MkdirAll(developerBin, 0755); err != nil {
		return err
	}
	for _, name := range []string{"xcodebuild", "xcode-select"} {
		if err := symlink(filepath.Join(cfg.XcodeBin(), name), filepath.Join(developerBin, name)); err != nil {
			return err
		}
	}
	for _, bin := range platformBins(view) {
		if err := overridePlatformBin(cfg, source, bin); err != nil {
			return err
		}
	}
	if err := bridgeToolchain(cfg, view); err != nil {
		return err
	}
	return convertSDKSettings(cfg, execx.Exec{}, view)
}

func copyVersion(source, view string) error {
	for _, candidate := range []string{
		filepath.Join(source, "Xcode.app", "Contents", "version.plist"),
		filepath.Join(source, "version.plist"),
	} {
		if config.IsFile(candidate) {
			return installutil.CopyFile(candidate, filepath.Join(view, "version.plist"), 0644)
		}
	}
	return nil
}

func platformBins(view string) []string {
	platforms, _ := os.ReadDir(filepath.Join(view, "Developer", "Platforms"))
	bins := []string{}
	for _, platform := range platforms {
		if !platform.IsDir() || !strings.HasSuffix(platform.Name(), ".platform") {
			continue
		}
		bins = append(bins, filepath.Join(view, "Developer", "Platforms", platform.Name(), "Developer", "usr", "bin"))
	}
	return bins
}

func overridePlatformBin(cfg config.Config, source, bin string) error {
	if err := os.MkdirAll(bin, 0755); err != nil {
		return err
	}
	tools := cfg.Path("apple-tools", "tools")
	ibtool := filepath.Join(tools, "ibtool")
	if !config.IsFile(ibtool) {
		relative, _ := filepath.Rel(source, bin)
		ibtool = filepath.Join(source, relative, "ibtool")
	}
	if config.IsFile(ibtool) {
		if err := installutil.CopyFile(ibtool, filepath.Join(bin, "ibtool"), 0755); err != nil {
			return err
		}
	}
	for _, name := range []string{"nibarchive.py", "keyorder.py", "ibmac.py"} {
		if helper := filepath.Join(tools, name); config.IsFile(helper) {
			if err := installutil.CopyFile(helper, filepath.Join(bin, name), 0644); err != nil {
				return err
			}
		}
	}
	return symlink(cfg.XcodeSweetpad(), filepath.Join(bin, "sweetpad"))
}

func bridgeToolchain(cfg config.Config, view string) error {
	toolchain := filepath.Join(view, "Developer", "Toolchains", "XcodeDefault.xctoolchain", "usr")
	include := filepath.Join(toolchain, "include", "swift")
	if err := os.MkdirAll(include, 0755); err != nil {
		return err
	}
	swiftInclude := filepath.Join(cfg.SwiftRoot(), "usr", "include", "swift")
	for _, name := range []string{"bridging", "bridging.modulemap"} {
		if source := filepath.Join(swiftInclude, name); config.IsFile(source) {
			if err := symlink(source, filepath.Join(include, name)); err != nil {
				return err
			}
		}
	}
	swiftLib := filepath.Join(toolchain, "lib", "swift")
	if err := os.MkdirAll(swiftLib, 0755); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(swiftLib, "clang")); err == nil {
		return nil
	}
	clang := filepath.Join(toolchain, "lib", "clang")
	entries, _ := os.ReadDir(clang)
	if len(entries) == 0 {
		return nil
	}
	last := entries[len(entries)-1].Name()
	return os.Symlink(filepath.Join("..", "clang", last), filepath.Join(swiftLib, "clang"))
}
