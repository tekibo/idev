package help

func xcodeToolsCommands() []*Command {
	return []*Command{
		{
			Name:        "carthage",
			Group:       "Build & Run",
			Summary:     "Run Carthage 0.40.0 on Linux.",
			Usage:       "idev carthage <args...>",
			Passthrough: true,
			Description: "Carthage is built from the pinned commit with the private Swift toolchain. bootstrap/update/build resolve the Cartfile, install prebuilt xcframeworks and build the rest with the xcode arm (idev xcodebuild). xcrun is the arm's; install with idev setup --xcode-tools.",
			Examples: []Example{
				example("Resolve and build the dependencies", "idev carthage bootstrap --use-xcframeworks --platform iOS"),
				example("Print the version", "idev carthage version"),
			},
		},
		{
			Name:        "xcodegen",
			Group:       "Build & Run",
			Summary:     "Run XcodeGen 2.49.0 on Linux.",
			Usage:       "idev xcodegen <args...>",
			Passthrough: true,
			Description: "Generates an .xcodeproj from a project.yml with the SettingPresets resource bundle. install with idev setup --xcode-tools; build the result with idev xcodebuild.",
			Examples: []Example{
				example("Generate the project", "idev xcodegen generate"),
				example("Print the version", "idev xcodegen version"),
			},
		},
		{
			Name:        "tuist",
			Group:       "Build & Run",
			Summary:     "Generate Tuist projects on Linux.",
			Usage:       "idev tuist <generate|dump|version|install> [--path DIR]",
			Passthrough: true,
			Description: "Runs Tuist's ProjectDescription manifests (Project.swift, Workspace.swift, Tuist/ProjectDescriptionHelpers) against the pinned 4.218.5 library, then writes the project with XcodeGen. install with idev setup --xcode-tools; build the workspace with idev xcodebuild.",
			Examples: []Example{
				example("Generate the project and workspace", "idev tuist generate"),
				example("Dump the manifest as Tuist's JSON", "idev tuist dump project"),
			},
		},
	}
}
