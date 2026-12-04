package help

func nativescriptCommand() *Command {
	return &Command{
		Name:    "nativescript",
		Group:   "Build & Run",
		Summary: "Prepare and build NativeScript iOS apps with private Node and the xcode arm.",
		Usage:   "idev nativescript <setup|prepare|build|doctor> [options]",
		Description: "prepare runs the pinned ns wrapper with private Node, then builds the Linux metadata generator " +
			"from the NativeScript/ios source pin and types the generated project. build prepares, then compiles it " +
			"with the generic xcode arm. The CocoaPods layer supplies the xcodeproj gem.",
		Children: []*Command{
			{Name: "setup", Summary: "Install the NativeScript payload and report its prerequisites.", Usage: "idev nativescript setup [--generator] [--dry-run]", Options: []Option{
				opt("--generator", "Build the platform metadata generator now."),
				opt("--dry-run", "Print the payload, pins, and paths without installing."),
			}},
			{Name: "prepare", Summary: "Write platforms/ios and its build fixes.", Usage: "idev nativescript prepare [DIR] [--dry-run]", Options: []Option{
				opt("--dry-run", "Print the exact command without running it."),
			}},
			{Name: "build", Summary: "Prepare and build the iOS app with the xcode arm.", Usage: "idev nativescript build [DIR] [--simulator|--device] [-c CONFIG] [--scheme NAME] [--dry-run] [-- XCODEBUILD_ARGS]", Options: []Option{
				opt("--simulator", "Build the arm64 simulator app. Default."),
				opt("--device", "Build an arm64 device app."),
				opt("-c, --configuration", "Build configuration. Default: Debug."),
				opt("--scheme NAME", "Xcode scheme when the project has several."),
				opt("--dry-run", "Print prepare and xcodebuild without running them."),
			}},
			{Name: "doctor", Summary: "Report the payload, Node, Python, pod, xcode arm, and generator.", Usage: "idev nativescript doctor [--json]", Options: []Option{
				opt("--json", "Emit the arm check as JSON."),
			}},
		},
		Examples: []Example{
			example("Install the arm", "idev setup --flow nativescript"),
			example("Prepare an app", "idev nativescript prepare"),
			example("Build the simulator app", "idev nativescript build --simulator"),
		},
	}
}
