package help

func xcodeBuildCommand() *Command {
	return &Command{
		Name:        "xcodebuild",
		Group:       "Build & Run",
		Summary:     "Run xcodebuild from the generic xcode arm.",
		Usage:       "idev xcodebuild [-project PATH | -workspace PATH] [actions and options...]",
		Passthrough: true,
		Description: "The xcode arm only. React Native and Expo projects are refused before a build starts; use idev rn or idev expo.",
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
			example("Build a workspace", "idev xcodebuild -workspace App.xcworkspace -scheme App build"),
		},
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
