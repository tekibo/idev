package help

func dotnetCommand() *Command {
	return &Command{
		Name:        "dotnet",
		Group:       "Build & Run",
		Summary:     "Set up and build .NET for iOS apps on the private SDK.",
		Usage:       "idev dotnet <setup|build|doctor> [args...]",
		Description: "The private .NET SDK and iOS workload live under $IDEV_HOME/dotnet. Builds use NativeAOT; no system .NET SDK is used after setup.",
		Children: []*Command{
			{Name: "setup", Summary: "Install the pinned .NET SDK and matching iOS workload.", Usage: "idev dotnet setup [--force] [--dry-run]", Options: []Option{
				opt("--force", "Reinstall the SDK, workload, hook, and Xcode stand-in."),
				opt("--dry-run", "Print the pins and paths without installing."),
			}},
			{Name: "build", Summary: "Build a net*-ios project for the simulator or device.", Passthrough: true, Usage: "idev dotnet build [--simulator|--device] [-c Debug|Release] [project] [-- msbuild args...]"},
			{Name: "doctor", Summary: "Report the private .NET SDK and iOS workload.", Usage: "idev dotnet doctor [--json]", Options: []Option{
				opt("--json", "Emit the .NET arm check as JSON."),
			}},
		},
	}
}
