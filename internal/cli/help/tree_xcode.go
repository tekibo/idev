package help

func xcodeBuildCommand() *Command {
	return &Command{
		Name:        "xcodebuild",
		Group:       "Build & Run",
		Summary:     "Run xcodebuild on the generic Xcode arm (Swift Build).",
		Usage:       "idev xcodebuild [-project PATH | -workspace PATH] [xcodebuild arguments...]",
		Passthrough: true,
		Description: "Builds an .xcodeproj or .xcworkspace with sweetpad's Linux CLI on Apple's Swift Build, using the arm's own Darwin SDK view. Supports build, clean, archive, -showBuildSettings, -list, -version, -showsdks, -showdestinations and -create-xcframework. Tests are refused on Linux. React Native and Expo projects are refused before a build starts; use idev rn or idev expo.",
		Options: []Option{
			opt("-project PATH", "Build an .xcodeproj."),
			opt("-workspace PATH", "Build an .xcworkspace."),
			opt("-scheme NAME", "Build one scheme."),
			opt("-configuration NAME", "Build configuration."),
			opt("-destination SPEC", "Run destination."),
			opt("-derivedDataPath PATH", "Derived data directory."),
			opt("-version", "Print the xcodebuild and Xcode versions."),
		},
		Examples: []Example{
			example("Build the project in the current directory", "idev xcodebuild build"),
			example("Build a workspace", "idev xcodebuild -workspace App.xcworkspace -scheme App build"),
			example("Print the schemes", "idev xcodebuild -list"),
			example("Show the SDK catalogue", "idev xcodebuild -showsdks"),
		},
	}
}

func xcbuildCommand() *Command {
	return &Command{
		Name:        "xcbuild",
		Group:       "Build & Run",
		Summary:     "Run the arm's older ninja builder (xcbuild.py).",
		Usage:       "idev xcbuild [xcbuild arguments...]",
		Passthrough: true,
		Description: "The compatibility engine used for Swift package directories and XCODEBUILD_ENGINE=xcbuild. It builds an .xcodeproj or .xcworkspace through the arm's ninja generator and the same private SDK view.",
	}
}

func xcodeCommand() *Command {
	return &Command{
		Name:    "xcode",
		Group:   "Setup",
		Summary: "Manage the idev-owned Xcode.xip files.",
		Usage:   "idev xcode <command> [options]",
		Children: []*Command{
			{
				Name:    "list",
				Summary: "List the available Xcode.xip files.",
				Usage:   "idev xcode list [--json]",
				Options: []Option{opt("--json", "Emit the list as JSON.")},
			},
			{
				Name:    "import",
				Summary: "Move an Xcode.xip into the idev folder.",
				Usage:   "idev xcode import <path> [--replace] [--json]",
				Options: []Option{
					opt("--replace", "Replace an existing Xcode.xip."),
					opt("--json", "Emit the list as JSON."),
				},
			},
			{Name: "select", Summary: "Select one Xcode.xip.", Usage: "idev xcode select <path>"},
			{Name: "remove", Summary: "Remove one Xcode.xip.", Usage: "idev xcode remove <path>"},
		},
	}
}
