package help

func godotCommand() *Command {
	return &Command{
		Name:    "godot",
		Group:   "Build & Run",
		Summary: "Export a Godot 4 iOS project and build it with the xcode arm.",
		Usage:   "idev godot <setup|export|build|doctor> [options]",
		Description: "setup installs the pinned Linux editor and iOS export template under $IDEV_HOME/games/godot " +
			"(URL and SHA-256 from sources.lock). export runs the editor headless and writes the Xcode project; " +
			"build then builds it with idev xcodebuild. The editor and template are never bundled in an idev release.",
		Children: []*Command{
			{Name: "setup", Summary: "Install the pinned Godot editor and iOS export template.", Usage: "idev godot setup [--force] [--dry-run]", Options: []Option{
				opt("--force", "Reinstall the pinned editor and template."),
				opt("--dry-run", "Print the pinned URLs and paths without installing."),
			}},
			{Name: "export", Summary: "Export the project's iOS Xcode project.", Usage: "idev godot export [--project DIR] [--out DIR] [--preset NAME]", Options: []Option{
				opt("--project DIR", "Project directory. Default: IDEV_PROJECT or the current directory."),
				opt("--out DIR", "Export directory. Default: DIR/build/godot-ios."),
				opt("--preset NAME", "Export preset. Default: the first iOS preset in export_presets.cfg."),
			}},
			{Name: "build", Summary: "Export the project and build it with the xcode arm.", Usage: "idev godot build [--project DIR] [--out DIR] [--preset NAME] [--release]", Options: []Option{
				opt("--release", "Build the Release configuration. Default: Debug."),
			}},
			{Name: "doctor", Summary: "Report the editor and export template.", Usage: "idev godot doctor [--json]", Options: []Option{
				opt("--json", "Emit the editor status as JSON."),
			}},
		},
		Examples: []Example{
			example("Install the pinned editor and templates", "idev godot setup"),
			example("Export and build", "idev godot build"),
		},
	}
}

func unityCommand() *Command {
	return &Command{
		Name:    "unity",
		Group:   "Build & Run",
		Summary: "Export a Unity iOS project with the external editor and build it with the xcode arm.",
		Usage:   "idev unity <setup|export|build|doctor> [options]",
		Description: "Unity is external: idev never installs the editor or touches its license. It drives UNITY_EDITOR " +
			"(or ~/Unity/Hub/Editor/<version>/Editor/Unity) in batchmode with IdevBuild.cs, fixes the exported project " +
			"for Linux IL2CPP, then builds it with idev xcodebuild.",
		Children: []*Command{
			{Name: "setup", Summary: "Refuse and explain the external Unity prerequisite.", Usage: "idev unity setup"},
			{Name: "export", Summary: "Export the project's iOS Xcode project.", Usage: "idev unity export [--project DIR] [--out DIR] [--device]", Options: []Option{
				opt("--project DIR", "Project directory. Default: IDEV_PROJECT or the current directory."),
				opt("--out DIR", "Export directory. Default: DIR/build/unity-ios."),
				opt("--device", "Export for devices instead of the arm64 simulator."),
			}},
			{Name: "build", Summary: "Export the project and build it with the xcode arm.", Usage: "idev unity build [--project DIR] [--out DIR] [--device]"},
			{Name: "doctor", Summary: "Report the external editor and its iOS Build Support.", Usage: "idev unity doctor [--project DIR] [--json]", Options: []Option{
				opt("--json", "Emit the editor status as JSON."),
			}},
		},
		Examples: []Example{
			example("Report the external editor", "idev unity doctor"),
			example("Export and build for the simulator", "idev unity build"),
		},
	}
}
