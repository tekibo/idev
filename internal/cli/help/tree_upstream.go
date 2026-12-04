package help

func upstreamCommands() []*Command {
	return []*Command{
		kmpCommand(),
		hostManifestsCommand(),
		simViewCommand(),
		machoLoadCommand(),
		compileAppIconCommand(),
	}
}

func upstreamExtraCommands() []*Command {
	return []*Command{
		xcodeProjectCommand(),
		ascCommand(),
		provisionDevCommand(),
		signDevCommand(),
		sdkFreeCommand(),
		tomaccoCommand(),
		ipsSymbolicateCommand(),
		tailnetTunnelCommand(),
	}
}

func kmpCommand() *Command {
	return &Command{
		Name:        "kmp",
		Group:       "Tools",
		Summary:     "Link a Kotlin Multiplatform iOS framework, or build its app.",
		Usage:       "idev kmp [project dir] [--module :path] [--target ios_arm64|ios_simulator_arm64] [--out dir] [--dynamic] [--xcframework]",
		Description: "Links the Kotlin Multiplatform framework without Gradle's Apple link task; a JDK on PATH and the project's Gradle wrapper are the only external prerequisites. Use `idev kmp build-app` to link the framework and build the xtool app in one step.",
		Passthrough: true,
		Options: []Option{
			opt("--module :path", "One Gradle module. Default: every framework project."),
			def("--target TARGET", "ios_arm64 or ios_simulator_arm64.", "ios_arm64"),
			opt("--out DIR", "Output directory. Default: <module>/build/omarchy-kmp/<target>."),
			opt("--dynamic", "Link a dynamic framework."),
			opt("--xcframework", "Wrap the framework as an xcframework."),
		},
		Children: []*Command{kmpBuildAppCommand()},
	}
}

func kmpBuildAppCommand() *Command {
	return &Command{
		Name:        "build-app",
		Group:       "Tools",
		Summary:     "Link the framework and build the xtool app around it.",
		Usage:       "idev kmp build-app [--simulator | --device [TEAMID]] [app dir]",
		Description: "Reads KMP_GRADLE_ROOT, KMP_MODULE and KMP_FRAMEWORK from xtool.env, links the framework when a Gradle source is newer, ships the app through apple-tools/ship.sh and copies the dependency Compose resources into the .app. KMP_FORCE=1 links again.",
		Passthrough: true,
		Options: []Option{
			opt("--simulator", "Build for the iOS Simulator (the default); install needs a booted simulator."),
			opt("--device [TEAMID]", "Build for an iPhone; optional 10-character team id."),
		},
		Env: []Env{
			{Name: "KMP_GRADLE_ROOT", Description: "Gradle root with gradlew, relative to the app (xtool.env)."},
			{Name: "KMP_MODULE", Description: "Module declaring binaries.framework. Default: :shared."},
			{Name: "KMP_FRAMEWORK", Description: "Framework base name. Default: Shared."},
			{Name: "KMP_FORCE", Description: "1 links the framework again even when it is up to date."},
		},
	}
}

func hostManifestsCommand() *Command {
	return &Command{
		Name:        "host-manifests",
		Group:       "Tools",
		Summary:     "Answer SwiftPM host manifest checks as on a Mac, direct and transitive.",
		Usage:       "idev host-manifests <package dir>",
		Passthrough: true,
		Options: []Option{
			opt("--self-test", "Run the built-in manifest checks."),
		},
	}
}

func simViewCommand() *Command {
	children := []*Command{}
	for _, name := range []string{"build", "test", "test-m3", "test-m4", "test-m5", "test-m6", "test-m7"} {
		children = append(children, &Command{
			Name: name, Summary: "Run simview " + name + ".", Usage: "idev simview " + name + " [args...]", Passthrough: true,
		})
	}
	return &Command{
		Name:        "simview",
		Group:       "Tools",
		Summary:     "Run the simview scripts.",
		Usage:       "idev simview <build|test|test-m3|test-m4|test-m5|test-m6|test-m7> [args...]",
		Passthrough: true,
		Children:    children,
	}
}

func machoLoadCommand() *Command {
	return &Command{
		Name:        "machoload",
		Group:       "Tools",
		Summary:     "Build the Mach-O loader experiment.",
		Usage:       "idev machoload [workdir]",
		Passthrough: true,
	}
}

func compileAppIconCommand() *Command {
	return &Command{
		Name:        "compile-app-icon",
		Group:       "Tools",
		Summary:     "Compile the app icon catalog into an app.",
		Usage:       "idev compile-app-icon <app>",
		Passthrough: true,
	}
}
