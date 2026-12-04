package help

func buildCommand() *Command {
	return &Command{
		Name:        "build",
		Group:       "Build & Run",
		Summary:     "Detect the project kind and build it with its arm.",
		Usage:       "idev build [--json] [--dry-run] [--project DIR] [--] [args...]",
		Description: "Detects an xtool SwiftUI, Expo, React Native, Flutter, Kotlin Multiplatform, or Rust project and runs the matching arm. Unknown kinds and the generic xcode arm are refused with a reason. Arguments after -- are passed to the arm.",
		Options: []Option{
			opt("--json", "Emit the detected kind and route as JSON without building."),
			opt("--dry-run", "Print the detected kind and route without building."),
			opt("--project DIR", "Project directory. Default: IDEV_PROJECT or the current directory."),
		},
		Examples: []Example{
			example("Build the current project", "idev build"),
			example("Report the route", "idev build --json"),
			example("Pass a release configuration", "idev build -- --configuration Release"),
		},
		JSON: []string{"kind", "label", "project", "arm", "args", "command", "routed", "reason"},
	}
}
