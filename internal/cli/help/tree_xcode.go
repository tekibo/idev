package help

func xcodeBuildCommand() *Command {
	return &Command{
		Name:        "xcodebuild",
		Group:       "Build & Run",
		Summary:     "Run xcodebuild on the generic Xcode arm (Swift Build).",
		Usage:       "idev xcodebuild [-project PATH | -workspace PATH] [xcodebuild arguments...]",
		Passthrough: true,
		Description: "Builds an .xcodeproj or .xcworkspace with sweetpad's Linux CLI on Apple's Swift Build, using the arm's own Darwin SDK view. Supports build, clean, archive, -exportArchive, -showBuildSettings, -list, -version, -showsdks, -showdestinations and -create-xcframework. Tests run on an x86Sim phone when x86Sim is installed; without one Linux has no simulator to run them. React Native and Expo projects are refused before a build starts; use idev rn or idev expo.",
		Options: []Option{
			opt("-project PATH", "Build an .xcodeproj."),
			opt("-workspace PATH", "Build an .xcworkspace, including a CocoaPods workspace after pod install."),
			opt("-scheme NAME", "Build one scheme."),
			opt("-configuration NAME", "Build configuration."),
			opt("-destination SPEC", "Run destination."),
			opt("-derivedDataPath PATH", "Derived data directory."),
			opt("-archivePath PATH", "Archive output for the archive action."),
			opt("-exportArchive", "Export an .xcarchive; a signed export needs an Apple identity."),
			opt("-version", "Print the xcodebuild and Xcode versions."),
		},
		Examples: []Example{
			example("Build the project in the current directory", "idev xcodebuild build"),
			example("Build a CocoaPods workspace", "idev xcodebuild -workspace App.xcworkspace -scheme App build"),
			example("Archive a project", "idev xcodebuild -project App.xcodeproj -scheme App -archivePath dist/App.xcarchive archive"),
			example("Export an archive", "idev xcodebuild -exportArchive -archivePath dist/App.xcarchive -exportPath dist/export"),
			example("Print the schemes", "idev xcodebuild -list"),
			example("Show the SDK catalogue", "idev xcodebuild -showsdks"),
		},
	}
}

func xcframeworkCommand() *Command {
	return &Command{
		Name:        "xcframework",
		Group:       "Build & Run",
		Summary:     "Wrap prebuilt frameworks or libraries as an .xcframework.",
		Usage:       "idev xcframework -framework PATH [-debug-symbols PATH]... | -library PATH [-headers PATH] [-debug-symbols PATH]... -output OUT.xcframework",
		Passthrough: true,
		Description: "Runs the arm's xcframework packager with its private environment; -create-xcframework is implied. Each slice's platform and variant come from its Mach-O load commands and its architectures from the binary, so LibraryIdentifier, SupportedPlatform and SupportedArchitectures match Xcode's.",
		Options: []Option{
			opt("-framework PATH", "A framework built for one platform. Repeatable."),
			opt("-library PATH", "A static library built for one platform. Repeatable."),
			opt("-headers PATH", "Public headers for a -library; copied to Headers/."),
			opt("-debug-symbols PATH", "A .dSYM or .bcsymbolmap for the preceding framework or library."),
			opt("-output PATH", "Output .xcframework path."),
			opt("-allow-internal-distribution", "Record that the framework allows internal distribution."),
		},
		Examples: []Example{
			example("Wrap an iOS and a simulator framework", "idev xcframework -framework ios/App.framework -framework ios-sim/App.framework -output dist/App.xcframework"),
			example("Wrap a static library with headers", "idev xcframework -library libApp.a -headers include -output dist/App.xcframework"),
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
