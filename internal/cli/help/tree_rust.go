package help

func rustCommand() *Command {
	return &Command{
		Name:    "rust",
		Group:   "Build & Run",
		Summary: "Build Rust iOS apps with the private rustup toolchain and the Darwin SDK.",
		Usage:   "idev rust <setup|build> [options]",
		Description: "setup downloads the pinned rustup-init and adds the two iOS targets under $IDEV_HOME/rust; " +
			"build runs rust/build.py with the private Python and cargo. No system rustup or cargo is used.",
		Children: []*Command{
			{Name: "setup", Summary: "Install the private rustup toolchain and iOS targets.", Usage: "idev rust setup [--check] [--force] [--json]", Options: []Option{
				opt("--check", "Report the toolchain, targets and C link check without installing."),
				opt("--force", "Reinstall the pinned toolchain."),
				opt("--json", "Emit the report as JSON."),
			}},
			{Name: "build", Summary: "Build the crate into an app bundle.", Usage: "idev rust build [--simulator|--device] [--release] [--target-dir DIR] [--bin NAME] [CRATE]", Options: []Option{
				opt("--simulator", "Build aarch64-apple-ios-sim. Default."),
				opt("--device", "Build aarch64-apple-ios."),
				opt("--release", "Build the release profile."),
				opt("--target-dir DIR", "Cargo target directory."),
				opt("--bin NAME", "Binary name when the package has several."),
			}},
		},
		Examples: []Example{
			example("Install the arm", "idev rust setup"),
			example("Build for the simulator", "idev rust build --simulator"),
			example("Build for a device", "idev rust build --device"),
		},
	}
}
