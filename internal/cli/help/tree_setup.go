package help

func setupCommands() []*Command {
	return []*Command{
		setupCommand(),
		nextCommand(),
		agentsCommand(),
		doctorCommand(),
		systemCommand(),
		devicesCommand(),
		runtimeCommand(),
		authCommand(),
		xcodeCommand(),
	}
}

func setupCommand() *Command {
	return &Command{
		Name:    "setup",
		Group:   "Setup",
		Summary: "Install the selected setup groups and components.",
		Usage:   "idev setup [--flow NAME] [--no-expo] [options]",
		Options: []Option{
			opt("--flow NAME", "Install one named setup flow."),
			opt("--no-expo", "Disable the Expo arm for the setup flow."),
			opt("--force", "Reinstall the selected components."),
			opt("--install-self", "Install the manager itself."),
			opt("--base", "Install the self-contained base."),
			opt("--runtime", "Install the private native runtime."),
			opt("--swift", "Install private Swift."),
			opt("--node", "Install private Node."),
			opt("--xtool", "Install the prebuilt xtool."),
			opt("--multi-platform", "Build the x86sim xtool for tvOS, watchOS and visionOS. Maintainer use."),
			opt("--source", "Build xtool from the pinned source. Maintainer use."),
			opt("--apple-tools", "Install the Darwin tools and OAM."),
			opt("--python", "Install the private portable Python."),
			opt("--pymobile", "Create the pymobiledevice3 venv on the private Python."),
			opt("--cocoapods", "Install portable Ruby and the pinned CocoaPods gem set."),
			opt("--payloads", "Install the release payloads."),
			opt("--rcodesign", "Install rcodesign."),
			opt("--ipsw", "Install ipsw."),
			opt("--swift-build", "Install Swift Build."),
			opt("--xcode", "Install the generic Xcode arm and its own SDK view."),
			opt("--xcode-tools", "Build Carthage, XcodeGen and Tuist from the pinned sources."),
			opt("--dotnet", "Install the private .NET SDK and iOS workload."),
			opt("--rust", "Install the private rustup toolchain and iOS targets."),
			opt("--shells", "Install the shell payload and pinned shell CLIs into the private npm prefix."),
			opt("--dry-run", "Print the plan without installing."),
			opt("--json", "Emit the base plan as JSON. Requires --base --dry-run."),
		},
		Examples: []Example{
			example("Preview Swift", "idev setup --swift --dry-run"),
			example("Install the base toolchain", "idev setup --base"),
		},
	}
}

func doctorCommand() *Command {
	return &Command{
		Name:    "doctor",
		Group:   "Setup",
		Summary: "Check tools, SDK, devices, and the current project.",
		Usage:   "idev doctor [--json] [--private] [--project DIR]",
		Options: []Option{
			opt("--json", "Emit the report as JSON."),
			opt("--private", "Check the private toolchain and SDK."),
			opt("--project DIR", "Project directory to include project checks."),
		},
	}
}

func systemCommand() *Command {
	return &Command{
		Name:    "system",
		Group:   "System",
		Summary: "Report the host floor.",
		Usage:   "idev system plan [--json]",
		Options: []Option{
			opt("--json", "Emit the host-floor report as JSON."),
		},
		Children: []*Command{
			{Name: "plan", Summary: "Report the host floor; it never installs anything.", Usage: "idev system plan [--json]", Options: []Option{
				opt("--json", "Emit the report as JSON."),
			}},
		},
	}
}

func devicesCommand() *Command {
	return &Command{
		Name:    "devices",
		Group:   "Devices",
		Summary: "List connected iOS devices.",
		Usage:   "idev devices [--json]",
		Options: []Option{opt("--json", "Emit the device list as JSON.")},
	}
}

func authCommand() *Command {
	return &Command{
		Name:        "auth",
		Group:       "Setup",
		Summary:     "Read the account status and migrate auth state.",
		Usage:       "idev auth <status|migrate|confirm> [--json]",
		Description: "Auth is read-only: idev runs xtool auth status only and never logs in, logs out, rotates or rewrites the token. Migrate keeps a backup until idev auth confirm.",
		Children: []*Command{
			{Name: "status", Summary: "Show the account status as JSON.", Usage: "idev auth status [--json]", Options: []Option{
				opt("--json", "Emit the parsed account status."),
			}},
			{Name: "migrate", Summary: "Move auth state under the private root.", Usage: "idev auth migrate [--bind] [--adopt] [--json]", Options: []Option{
				opt("--bind", "Print the privileged bind-mount shim instead of a symlink."),
				opt("--adopt", "Re-record the current account after an intentional login."),
				opt("--json", "Emit the migration result as JSON."),
			}},
			{Name: "confirm", Summary: "Remove the migration backup.", Usage: "idev auth confirm [--json]", Options: []Option{
				opt("--json", "Emit the removed path as JSON."),
			}},
		},
	}
}
