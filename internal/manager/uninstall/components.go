package uninstall

import (
	"github.com/tekibo/idev/internal/platform/config"
)

// Component is one managed install unit.
type Component struct {
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Keepable  bool     `json:"keepable"`
	Installed bool     `json:"installed"`
	Keep      bool     `json:"keep"`
	Paths     []string `json:"paths"`
}

// spec describes one component's owned paths.
type spec struct {
	ID       string
	Label    string
	Keepable bool
	Paths    func(config.Config) []string
}

// specs returns the component map in report order.
func specs() []spec {
	return []spec{
		{ID: "swift", Label: "Swift toolchain and SourceKit-LSP", Keepable: true, Paths: swiftPaths},
		{ID: "runtime", Label: "Private native runtime (git, OpenSSL, libimobiledevice, helpers)", Keepable: true, Paths: runtimePaths},
		{ID: "node", Label: "Private Node runtime", Keepable: true, Paths: homePaths("node")},
		{ID: "xtool", Label: "xtool signer", Keepable: true, Paths: xtoolPaths},
		{ID: "python", Label: "Portable Python runtime", Keepable: true, Paths: pythonPaths},
		{ID: "pymobiledevice3", Label: "pymobiledevice3 device tool", Keepable: true, Paths: pymobilePaths},
		{ID: "cocoapods", Label: "Portable Ruby and CocoaPods layer", Keepable: true, Paths: cocoapodsPaths},
		{ID: "rcodesign", Label: "rcodesign binary", Keepable: true, Paths: binPaths("rcodesign")},
		{ID: "ipsw", Label: "ipsw binary", Keepable: true, Paths: binPaths("ipsw")},
		{ID: "swift-build", Label: "Swift Build and React Native engine", Paths: swiftBuildPaths},
		{ID: "react-native", Label: "React Native & Expo build engine", Paths: homePaths("react-native")},
		{ID: "flutter", Label: "Flutter scripts", Paths: homePaths("flutter")},
		{ID: "kmp", Label: "Kotlin Multiplatform scripts", Paths: homePaths("kmp")},
		{ID: "dotnet", Label: ".NET for iOS SDK and workload", Paths: dotnetPaths},
		{ID: "rust", Label: "Rust toolchain and iOS targets", Keepable: true, Paths: rustPaths},
		{ID: "nativescript", Label: "NativeScript scripts and metadata generator", Paths: nativescriptPaths},
		{ID: "games", Label: "Godot editor, iOS templates, and game shell drivers", Keepable: true, Paths: homePaths("games")},
		{ID: "shells", Label: "JavaScript shell CLIs (Capacitor, Cordova)", Keepable: true, Paths: homePaths("shells")},
		{ID: "apple-tools", Label: "Darwin tools, OAM payload, and iPad viewer", Paths: appleToolsPaths},
		{ID: "agents", Label: "Agent skill", Paths: agentPaths},
		{ID: "sdk", Label: "Darwin SDK", Paths: sdkPaths},
		{ID: "state", Label: "idev state and logs", Paths: statePaths},
		{ID: "xcode-arm", Label: "Generic Xcode arm and SDK view", Keepable: true, Paths: xcodeArmPaths},
		{ID: "xcode-tools", Label: "Carthage, XcodeGen and Tuist", Keepable: true, Paths: homePaths("xcode-tools")},
		{ID: "xcode", Label: "Xcode.xip", Paths: xcodePaths},
		{ID: "config", Label: "idev config and flow plan", Paths: homePaths("config")},
		{ID: "cache", Label: "idev caches", Paths: homePaths("cache")},
	}
}

// buildComponents returns the installed components with existing paths.
func buildComponents(cfg config.Config) []Component {
	var components []Component
	for _, item := range specs() {
		paths := existing(item.Paths(cfg))
		if len(paths) == 0 {
			continue
		}
		components = append(components, Component{
			ID:        item.ID,
			Label:     item.Label,
			Keepable:  item.Keepable,
			Installed: true,
			Paths:     paths,
		})
	}
	return components
}

// nativescriptPaths returns the shell payload and its metadata generator.
func nativescriptPaths(cfg config.Config) []string {
	return []string{cfg.NativescriptRoot()}
}
