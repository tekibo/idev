# Generic Xcode arm

The xcode arm builds ordinary `.xcodeproj`/`.xcworkspace` projects with
sweetpad's Linux CLI on Apple's Swift Build, using its own Darwin SDK view at
`$IDEV_HOME/xcode/sdk-view`. The shared Darwin SDK is never mutated.

```bash
idev setup --xcode           # the arm and its SDK view
idev setup --xcode-tools     # Carthage, XcodeGen, Tuist
idev setup --cocoapods       # a Podfile workspace
```

React Native and Expo projects are refused by this arm before a build starts;
use `idev expo`, `idev rn` or `idev build`.

## xcodebuild

```bash
idev xcodebuild -project App.xcodeproj -scheme App build
idev xcodebuild -workspace App.xcworkspace -scheme App -configuration Release build
idev xcodebuild -project App.xcodeproj -scheme App archive -archivePath dist/App.xcarchive
idev xcodebuild -exportArchive -archivePath dist/App.xcarchive -exportPath dist/export
idev xcodebuild -project App.xcodeproj -list
idev xcodebuild -version
```

Supports `build`, `clean`, `archive`, `-exportArchive`, `-showBuildSettings`,
`-list`, `-version`, `-showsdks`, `-showdestinations` and `-create-xcframework`.
Common options: `-project`, `-workspace`, `-scheme`, `-configuration`,
`-destination`, `-derivedDataPath`, `-archivePath`.

A plain build writes derived data under the private root
(`$IDEV_HOME/xcode/derived-data`) unless `-derivedDataPath` is given.

Tests (`test`, `test-without-building`, `build-for-testing`) run on an x86Sim
phone when x86Sim is installed; without it there is no simulator and the
destination match fails. `-showdestinations` lists x86Sim's devices.

## xcbuild

`idev xcbuild` is the older ninja-based compatibility engine, used for Swift
package directories and when `XCODEBUILD_ENGINE=xcbuild` is set. It builds an
`.xcodeproj` or `.xcworkspace` through the arm's ninja generator and the same
private SDK view. It is build-only: `idev xcodebuild` is the full path.

## CocoaPods

```bash
idev pod install
idev pod update
```

Runs the private Ruby and pinned gem tree with the Linux hooks and shims, one
Node preload, and the Expo autolinking patch. The patch uses
`$IDEV_HOME/python/bin/python3` and fails with that path when the interpreter
is missing. No system Ruby, gem, Bundler or `python3` is used.

## Archives and xcframeworks

```bash
idev xcarchive -workspace App.xcworkspace -scheme App -archivePath dist/App.xcarchive
idev xcframework -framework ios/App.framework -framework ios-sim/App.framework -output dist/App.xcframework
idev xcframework -library libApp.a -headers include -debug-symbols App.dSYM -output dist/App.xcframework
```

`idev xcarchive` with an app and `--dsym` packages existing build output;
with `-project`, `-workspace`, `-archivePath` or a project in the current
directory it builds through this arm. Export the archive with
`idev xcodebuild -exportArchive`.

`idev xcframework` implies `-create-xcframework`. Each slice's platform and
variant come from its Mach-O load commands and its architectures from the
binary, so `LibraryIdentifier`, `SupportedPlatform` and
`SupportedArchitectures` match Xcode's.

## Project generation tools

```bash
idev carthage bootstrap
idev carthage update --use-xcframeworks
idev xcodegen generate
idev tuist generate
idev tuist dump
```

Carthage resolves the Cartfile, installs prebuilt xcframeworks and builds the
rest with this arm's `xcodebuild`. XcodeGen writes an `.xcodeproj` from
`project.yml`. Tuist runs `Project.swift`/`Workspace.swift` against the pinned
ProjectDescription library and writes the project with XcodeGen. Install them
with `idev setup --xcode-tools`.

## Language server

```bash
idev lsp
```

Speaks SourceKit-LSP over stdio. It uses a compatible host `swift`/`sourcekit-lsp`
when setup selected one, otherwise `$IDEV_HOME/bin/sourcekit-lsp` matching the
pinned private Swift.
