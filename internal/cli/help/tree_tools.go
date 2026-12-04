package help

func toolCommands() []*Command {
	return append([]*Command{
		xtoolCommand(),
		xtoolMultiPlatformCommand(),
		dsCommand(),
		sdkCommand(),
		helpCommand(),
	}, append(upstreamCommands(), append(upstreamExtraCommands(), xcodeToolsCommands()...)...)...)
}

func xtoolCommand() *Command {
	return &Command{
		Name:        "xtool",
		Group:       "Tools",
		Summary:     "Run any xtool command with the private environment.",
		Usage:       "idev xtool <args...>",
		Passthrough: true,
	}
}

func xtoolMultiPlatformCommand() *Command {
	return &Command{
		Name:        "xtool-mp",
		Group:       "Tools",
		Summary:     "Run the x86sim xtool for tvOS, watchOS and visionOS.",
		Usage:       "idev xtool-mp <args...>",
		Passthrough: true,
		Description: "Uses the multi-platform xtool from idev setup --multi-platform. idev xtool selects it automatically for a non-iOS --triple.",
	}
}

func dsCommand() *Command {
	return &Command{
		Name:        "ds",
		Group:       "Tools",
		Summary:     "Run xtool ds with the private environment.",
		Usage:       "idev ds <args...>",
		Passthrough: true,
	}
}

func sdkCommand() *Command {
	return &Command{
		Name:        "sdk",
		Group:       "Tools",
		Summary:     "Run xtool sdk and read the parsed status.",
		Usage:       "idev sdk <args...>",
		Passthrough: true,
		Description: "Use 'idev sdk status --json' for the parsed SDK status. 'idev sdk build' rebuilds from a user-supplied Xcode with the pinned multi-platform archives and asserts the SDK stamp.",
		Children: []*Command{
			{Name: "status", Summary: "Show the SDK status.", Usage: "idev sdk status [--json]", Options: []Option{
				opt("--json", "Emit the parsed SDK status."),
			}},
			{Name: "build", Summary: "Build the multi-platform SDK from Xcode.xip.", Usage: "idev sdk build <Xcode.xip|Xcode.app> <outdir> [--install] [--json]", Options: []Option{
				opt("--install", "Install the bundle after the stamp check."),
				opt("--json", "Emit the build result."),
			}},
		},
	}
}

func helpCommand() *Command {
	return &Command{
		Name:    "help",
		Group:   "Tools",
		Summary: "Show focused help for a command or subcommand.",
		Usage:   "idev help [command] [subcommand] [--json]",
		Options: []Option{opt("--json", "Emit the help tree as JSON.")},
		Examples: []Example{
			example("Project info help", "idev help project info"),
			example("Expo run:ios help", "idev help expo run:ios"),
		},
	}
}
