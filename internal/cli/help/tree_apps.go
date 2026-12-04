package help

func installAppCommand() *Command {
	return &Command{
		Name:    "install-app",
		Group:   "Devices",
		Summary: "Sign, install, and launch one app bundle.",
		Usage:   "idev install-app --bundle <app> --bundle-id <id> [--udid <udid>] [--dev-server-url <url>]",
		Options: []Option{
			req("--bundle PATH", "Path to the .app or .ipa bundle."),
			req("--bundle-id ID", "Installed bundle identifier."),
			opt("--udid UDID", "Device UDID. Default: the only connected device."),
			opt("--dev-server-url URL", "Initial dev-server URL for a dev client."),
		},
	}
}

func launchAppCommand() *Command {
	return &Command{
		Name:    "launch-app",
		Group:   "Devices",
		Summary: "Launch an installed app on one device.",
		Usage:   "idev launch-app --bundle-id <id> [--udid <udid>]",
		Options: []Option{
			req("--bundle-id ID", "Installed bundle identifier."),
			opt("--udid UDID", "Device UDID. Default: the only connected device."),
		},
	}
}

func simctlRemoteCommand() *Command {
	return &Command{
		Name:        "simctl-remote",
		Group:       "Devices",
		Summary:     "Build a simulator app and install it on a remote Mac simulator.",
		Usage:       "idev simctl-remote [app package dir relative to the builder home]",
		Description: "Default app package: apps/HelloOmarchy. Requires the Arch chroot runner named by ARCHRUN.",
		Env: []Env{
			{Name: "SIM_MAC", Description: "ssh target of a Mac with Xcode. Required."},
			{Name: "SIM_DEVICE", Description: "Simulator name. Default: iPhone 17 Pro."},
			{Name: "SIM_SDK_BUNDLE", Description: "Darwin SDK bundle path inside the chroot. Required."},
			{Name: "SIM_BUNDLE_ID", Description: "Bundle identifier. Default: the app's xtool.yml bundleID."},
			{Name: "SIM_OUT", Description: "Screenshot path. Default: /tmp/<name>-sim.png."},
			{Name: "DEPLOY_TARGET", Description: "iOS deployment target. Default: 17.0."},
			{Name: "ARCHRUN", Description: "Chroot runner script. Default: ~/tmp/apple-dev/archrun.sh."},
			{Name: "ARCHROOT", Description: "Chroot home holding the app package. Default: ~/tmp/apple-dev/arch/root.x86_64/home/builder."},
		},
	}
}

func uninstallAppCommand() *Command {
	return &Command{
		Name:    "uninstall-app",
		Group:   "Devices",
		Summary: "Remove an installed app from one device.",
		Usage:   "idev uninstall-app --bundle-id <id> [--udid <udid>]",
		Options: []Option{
			req("--bundle-id ID", "Installed bundle identifier."),
			opt("--udid UDID", "Device UDID. Default: the only connected device."),
		},
	}
}
