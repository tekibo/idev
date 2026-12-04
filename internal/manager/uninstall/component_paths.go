package uninstall

import (
	"os"
	"path/filepath"

	"github.com/tekibo/idev/internal/platform/config"
)

// swiftPaths returns the Swift toolchain, its links, and its cache root.
func swiftPaths(cfg config.Config) []string {
	paths := scanDirs(cfg.Path("toolchains"), "swift-")
	for _, name := range []string{"swift", "swiftc", "sourcekit-lsp"} {
		paths = append(paths, cfg.Path("bin", name))
	}
	return paths
}

// xtoolPaths returns every xtool build root and the manager link.
func xtoolPaths(cfg config.Config) []string {
	paths := scanDirs(cfg.Path("lib", "xtool"), "")
	paths = append(paths, scanDirs(cfg.Path("lib", "xtool-mp"), "")...)
	return append(paths, cfg.Path("bin", "xtool"))
}

// runtimePaths returns the native runtime tree and its wrapper links.
func runtimePaths(cfg config.Config) []string {
	paths := []string{cfg.RuntimeRoot()}
	for _, component := range cfg.Lock.Runtime.Components {
		for _, bin := range component.Bins {
			paths = append(paths, cfg.Path("bin", bin))
		}
	}
	return paths
}

// pythonPaths returns the portable Python root and its manager links.
func pythonPaths(cfg config.Config) []string {
	return []string{cfg.PythonRoot(), cfg.PythonLink(), cfg.PythonAlias()}
}

// pymobilePaths returns the private venv and its manager link.
func pymobilePaths(cfg config.Config) []string {
	return []string{cfg.PymobileRoot(), cfg.Path("bin", "pymobiledevice3")}
}

// cocoapodsPaths returns the portable Ruby, gem tree, hooks, and wrapper.
func cocoapodsPaths(cfg config.Config) []string {
	return []string{cfg.CocoaPodsRoot(), cfg.Path("bin", "pod")}
}

// swiftBuildPaths returns the build service, the Expo engine, and its bundles.
func swiftBuildPaths(cfg config.Config) []string {
	paths := []string{cfg.Path("bin", "SWBBuildService"), cfg.Path("bin", "expo-build-bin")}
	return append(paths, scanSuffix(cfg.Path("bin"), ".bundle")...)
}

// sdkPaths returns the one managed Darwin SDK bundle.
func sdkPaths(cfg config.Config) []string {
	return []string{cfg.SDKRegistration()}
}

// appleToolsPaths returns the payload, the viewer link, and its user entries.
func appleToolsPaths(cfg config.Config) []string {
	return []string{
		cfg.Path("apple-tools"),
		cfg.Path("bin", "ipad-screen"),
		filepath.Join(config.UserHome(), ".local", "share", "applications", "idev-ipad-screen.desktop"),
		filepath.Join(config.UserHome(), ".config", "systemd", "user", "ipad-screen@.service"),
	}
}

// agentPaths returns the embedded skill and its agent links.
func agentPaths(cfg config.Config) []string {
	home := config.UserHome()
	return []string{
		cfg.Path("skills"),
		filepath.Join(home, ".claude", "skills", "idev"),
		filepath.Join(home, ".agents", "skills", "idev"),
	}
}

// binPaths returns one exact binary path.
func binPaths(name string) func(config.Config) []string {
	return func(cfg config.Config) []string {
		return []string{cfg.Path("bin", name)}
	}
}

// homePaths returns one exact private-home child.
func homePaths(name string) func(config.Config) []string {
	return func(cfg config.Config) []string {
		return []string{cfg.Path(name)}
	}
}

// dotnetPaths returns the .NET arm root and its manager link.
func dotnetPaths(cfg config.Config) []string {
	return []string{cfg.DotnetRoot(), cfg.DotnetLink()}
}

// statePaths returns the state entries except the preserved auth state.
func statePaths(cfg config.Config) []string {
	entries, err := os.ReadDir(cfg.Path("state"))
	if err != nil {
		return nil
	}
	protected := map[string]bool{
		"xtool": true, "pymobiledevice3": true, "auth.json": true, "auth-backup": true,
	}
	paths := []string{}
	for _, entry := range entries {
		if protected[entry.Name()] {
			continue
		}
		paths = append(paths, cfg.Path("state", entry.Name()))
	}
	return paths
}
