package help

func capacitorCommand() *Command {
	return &Command{
		Name:        "capacitor",
		Aliases:     []string{"cap"},
		Group:       "Build & Run",
		Summary:     "Add, sync, and build a Capacitor or Ionic iOS app.",
		Usage:       "idev capacitor <add|sync|build> [options]",
		Description: "Runs the pinned Capacitor CLI on the private Node runtime, then builds the generated project with the xcode arm. Ionic apps use the same engine; idev ionic requires the Ionic markers.",
		Options:     shellOptions(),
		Children: []*Command{
			{Name: "add", Summary: "Generate the ios/App Xcode project.", Usage: "idev capacitor add [options]", Options: shellOptions()},
			{Name: "sync", Summary: "Copy the web assets and sync plugins.", Usage: "idev capacitor sync [options]", Options: shellOptions()},
			{Name: "build", Summary: "Sync and build the generated Xcode project.", Usage: "idev capacitor build [--device] [--release] [options]", Options: shellOptions()},
		},
		Examples: []Example{
			example("Generate and build the iOS app", "idev capacitor build"),
			example("Only write ios/App", "idev capacitor add"),
		},
	}
}

func ionicCommand() *Command {
	command := capacitorCommand()
	command.Name = "ionic"
	command.Aliases = nil
	command.Summary = "Add, sync, and build an Ionic app on the Capacitor engine."
	command.Description = "Requires the Ionic project markers (ionic.config.json or an @ionic/* package), then runs the same Capacitor CLI and xcode arm as idev capacitor."
	command.Children = []*Command{
		{Name: "add", Summary: "Generate the ios/App Xcode project.", Usage: "idev ionic add [options]", Options: shellOptions()},
		{Name: "sync", Summary: "Copy the web assets and sync plugins.", Usage: "idev ionic sync [options]", Options: shellOptions()},
		{Name: "build", Summary: "Sync and build the generated Xcode project.", Usage: "idev ionic build [--device] [--release] [options]", Options: shellOptions()},
	}
	return command
}

func cordovaCommand() *Command {
	return &Command{
		Name:        "cordova",
		Group:       "Build & Run",
		Summary:     "Add, prepare, and build a Cordova iOS app.",
		Usage:       "idev cordova <add|prepare|build> [options]",
		Description: "Runs the pinned Cordova CLI on the private Node runtime. prepare adds the ios platform when it is missing, copies www/, then build uses the xcode arm on platforms/ios.",
		Options:     shellOptions(),
		Children: []*Command{
			{Name: "add", Summary: "Add the ios platform.", Usage: "idev cordova add [options]", Options: shellOptions()},
			{Name: "prepare", Summary: "Prepare platforms/ios.", Usage: "idev cordova prepare [options]", Options: shellOptions()},
			{Name: "build", Summary: "Prepare and build platforms/ios.", Usage: "idev cordova build [--device] [--release] [options]", Options: shellOptions()},
		},
	}
}

func shellOptions() []Option {
	return []Option{
		opt("--dry-run", "Print the CLI and private prefix without running."),
		opt("--json", "Emit the plan as JSON without running."),
		opt("--release", "Build the Release configuration."),
		opt("--device", "Build for a device instead of the default simulator."),
	}
}
