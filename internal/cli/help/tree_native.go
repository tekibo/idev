package help

func nativeCommands() []*Command {
	return []*Command{
		swiftCommand(),
		podCommand(),
		lspCommand(),
		flutterCommand(),
		nativescriptCommand(),
		dotnetCommand(),
		rustCommand(),
		godotCommand(),
		unityCommand(),
		capacitorCommand(),
		ionicCommand(),
		cordovaCommand(),
		shipCommand(),
		shipMacCommand(),
		xcarchiveCommand(),

		deviceRunCommand(),
	}
}

func swiftCommand() *Command {
	return &Command{
		Name:        "swift",
		Group:       "Build & Run",
		Summary:     "Run the xtool SwiftPM flow.",
		Usage:       "idev swift <command> [args...]",
		Passthrough: true,
		Description: "The manager runs xtool with the private Swift, SDK, and Swift Build environment.",
		Children: []*Command{
			{Name: "build", Summary: "Build the SwiftPM app.", Passthrough: true, Usage: "idev swift build [args...]"},
			{Name: "run", Summary: "Build, install, and launch the SwiftPM app.", Passthrough: true, Usage: "idev swift run [args...]"},
			{Name: "new", Summary: "Create a new xtool SwiftPM project.", Passthrough: true, Usage: "idev swift new [args...]"},
			{Name: "generate-xcode-project", Summary: "Generate the Xcode project.", Passthrough: true, Usage: "idev swift generate-xcode-project [args...]"},
			{Name: "build-server", Summary: "Run the Swift Build server.", Passthrough: true, Usage: "idev swift build-server [args...]"},
		},
	}
}

func podCommand() *Command {
	return &Command{
		Name:        "pod",
		Group:       "Build & Run",
		Summary:     "Run the private CocoaPods wrapper.",
		Usage:       "idev pod [args...]",
		Passthrough: true,
		Description: "Uses the private Ruby and pinned gems. The Expo autolinking patch uses " +
			"$IDEV_HOME/python/bin/python3 and fails with that path when the interpreter is absent.",
	}
}

func lspCommand() *Command {
	return &Command{
		Name:        "lsp",
		Group:       "Tools",
		Summary:     "Run SourceKit-LSP over stdio using the host or private Swift provider.",
		Usage:       "idev lsp [args...]",
		Passthrough: true,
		Description: "Uses a compatible host swift/sourcekit-lsp when selected by setup; otherwise runs $IDEV_HOME/bin/sourcekit-lsp. The LSP initialize/root replay is unchanged.",
	}
}

func flutterCommand() *Command {
	return &Command{
		Name:    "flutter",
		Group:   "Build & Run",
		Summary: "Run the pinned Flutter setup, build, and ship scripts on the private toolchain.",
		Usage:   "idev flutter <setup|build|ship> [args...] [--dry-run]",
		Options: []Option{
			opt("--dry-run", "Print the exact command without running it."),
		},
		Children: []*Command{
			{Name: "setup", Summary: "Build the Linux gen_snapshot for the Flutter SDK on PATH (idev does not bundle Flutter).", Usage: "idev flutter setup [args...] [--dry-run]", Options: []Option{
				opt("--dry-run", "Print the exact command without running it."),
			}},
			{Name: "build", Summary: "Build the Flutter iOS app for a device, including Runner resources and pod-only plugins.", Usage: "idev flutter build [args...] [--dry-run]", Options: []Option{
				opt("--dry-run", "Print the exact command without running it."),
			}},
			{Name: "ship", Summary: "Sign and ship the Flutter app; simulator builds are refused.", Usage: "idev flutter ship [args...] [--dry-run]", Options: []Option{
				opt("--dry-run", "Print the exact command without running it."),
			}},
		},
	}
}
