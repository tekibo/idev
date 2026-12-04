package help

func xcarchiveCommand() *Command {
	return &Command{
		Name:        "xcarchive",
		Group:       "Build & Run",
		Summary:     "Build an .xcarchive from a project or package a built .app.",
		Usage:       "idev xcarchive [<app> [-o OUT.xcarchive] [--dsym PATH]... | -project P | -workspace W -scheme S [-archivePath A]] [options]",
		Description: "With an app and optional dSYMs it packages the xtool/RN build output as a standard .xcarchive. With -project, -workspace, -archivePath or a project in the current directory it builds through the generic Xcode arm; archive defaults to build/<scheme>.xcarchive. Use idev xcodebuild -exportArchive to export an archive.",
		Options: []Option{
			opt("-o, --output PATH", "Output .xcarchive path. Package mode defaults beside the app; arm mode defaults to build/<scheme>.xcarchive."),
			opt("--dsym PATH", "A .dSYM bundle or a directory of *.dSYM bundles. Repeatable; package mode only."),
			opt("--name NAME", "Archive Name. Default: CFBundleName or the app stem."),
			opt("--scheme NAME", "Archive SchemeName, or the scheme to build in arm mode."),
			opt("-project PATH", "Build this .xcodeproj through the generic Xcode arm."),
			opt("-workspace PATH", "Build this .xcworkspace through the generic Xcode arm."),
			opt("-archivePath PATH", "Archive output in arm mode (the xcodebuild spelling)."),
			opt("--signing-identity NAME", "Override ApplicationProperties.SigningIdentity."),
			opt("--team TEAMID", "Override the 10-character ApplicationProperties.Team."),
			opt("--creation-date WHEN", "ISO-8601 UTC timestamp or integer epoch seconds."),
		},
		Env: []Env{
			{Name: "SOURCE_DATE_EPOCH", Description: "Deterministic CreationDate when --creation-date is absent."},
		},
		Examples: []Example{
			example("Package an app and a dSYM directory", "idev xcarchive build/App.app --dsym build/dSYMs -o dist/App.xcarchive"),
			example("Archive a project through the Xcode arm", "idev xcarchive -project App.xcodeproj -scheme App -o dist/App.xcarchive"),
			example("Archive a CocoaPods workspace", "idev xcarchive -workspace App.xcworkspace -scheme App -o dist/App.xcarchive"),
		},
	}
}

func shipMacCommand() *Command {
	return &Command{
		Name:    "ship-mac",
		Group:   "Build & Run",
		Summary: "Build, sign, and optionally notarize a macOS .app from a SwiftPM package.",
		Usage:   "idev ship-mac [--notarize]",
		Options: []Option{
			opt("--notarize", "Notarize and staple; needs a Developer ID identity and App Store Connect API values."),
		},
		Env: []Env{
			{Name: "PRODUCT", Description: "Executable product. Default: the package's only executable."},
			{Name: "BUNDLE_ID", Description: "Bundle identifier. Default: xtool.yml bundleID."},
			{Name: "VERSION", Description: "CFBundleShortVersionString. Default: 1.0."},
			{Name: "BUILD_NUMBER", Description: "CFBundleVersion. Default: UTC yyyymmddHHMM."},
			{Name: "DEVELOPER_ID_DIR", Description: "Directory with key.pem and cert.pem for Developer ID signing."},
			{Name: "ASC_KEY_PATH", Description: "App Store Connect API key for --notarize."},
			{Name: "ASC_ISSUER_ID", Description: "App Store Connect issuer ID for --notarize."},
			{Name: "ASC_KEY_ID", Description: "App Store Connect key ID for --notarize."},
		},
	}
}

func shipCommand() *Command {
	return &Command{
		Name:    "ship",
		Group:   "Build & Run",
		Summary: "Build and ship an xtool SwiftUI app.",
		Usage:   "idev ship [--upload] [--xcarchive [PATH]] | [--device [TEAMID]] | [--simulator] [--xcode-version V] [--xcode-build B]",
		Description: "The xtool SwiftUI path. React Native projects route through idev rn and accept " +
			"--xcarchive and --simulator (the RN simulator layout is build-only on Linux); Expo projects are refused and use idev expo.",
		Options: []Option{
			opt("--upload", "Sign with the App Store identity and upload; needs ASC_KEY_ID, ASC_ISSUER_ID, ASC_KEY_PATH."),
			opt("--xcarchive [PATH]", "Also write a standard .xcarchive with Products, dSYMs, and Info.plist."),
			opt("--device [TEAMID]", "Build for a device install, optionally filling the team prefix."),
			opt("--simulator", "Build the device app layout for the simulator and install into a booted one."),
			opt("--xcode-version V", "Xcode version for DTXcode when the SDK came from a .xip."),
			opt("--xcode-build B", "Xcode build number for DTXcode."),
		},
		Env: []Env{
			{Name: "TRIPLE", Description: "Build another target, e.g. arm64-apple-tvos; simulator builds default to arm64-apple-ios-simulator."},
			{Name: "SIM_MAC", Description: "ssh target of a Mac with Xcode for --simulator; otherwise a local booted simulator is required."},
			{Name: "BUILD_NUMBER", Description: "CFBundleVersion. Default: UTC yyyymmddHHMM."},
			{Name: "CONFIGURATION", Description: "Build configuration. Default: release."},
			{Name: "ASC_KEY_ID", Description: "App Store Connect key ID for --upload."},
			{Name: "ASC_ISSUER_ID", Description: "App Store Connect issuer ID for --upload."},
			{Name: "ASC_KEY_PATH", Description: "App Store Connect .p8 key path for --upload."},
		},
		Examples: []Example{
			example("Build and validate offline", "idev ship"),
			example("Write an archive", "idev ship --xcarchive dist/App.xcarchive"),
			example("Build a tvOS device app", "TRIPLE=arm64-apple-tvos idev ship --device"),
		},
	}
}
