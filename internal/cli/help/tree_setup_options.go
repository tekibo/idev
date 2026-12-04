package help

func setupOptions() []Option {
	return []Option{
		opt("--flow NAME", "Install one named setup flow."),
		opt("--nativescript", "Install the NativeScript flow: payload, CocoaPods layer, and xcode arm."),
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
		opt("--games", "Install the Godot editor and iOS template, and the Unity export driver."),
		opt("--shells", "Install the shell payload and pinned shell CLIs into the private npm prefix."),
		opt("--dry-run", "Print the plan without installing."),
		opt("--json", "Emit the base plan as JSON. Requires --base --dry-run."),
	}
}
