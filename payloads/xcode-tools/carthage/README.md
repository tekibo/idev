# Carthage on Linux

[Carthage](https://github.com/Carthage/Carthage) 0.40.0, built from source with
the private Swift toolchain. It runs `carthage bootstrap` / `update` / `build`
for an app's Cartfile on Linux: it resolves and checks out the dependencies,
installs the prebuilt xcframeworks their releases ship, and builds the others
from their own Xcode projects with the xcode arm's `xcodebuild`, into
`Carthage/Build/*.xcframework` as on a Mac. The app's Xcode project then builds
with `idev xcodebuild`.

```
idev setup --xcode --xcode-tools
cd MyApp
idev carthage bootstrap --use-xcframeworks --platform iOS --cache-builds
idev xcodebuild -project MyApp.xcodeproj -scheme MyApp -destination 'generic/platform=iOS Simulator' build
```

`idev setup --xcode-tools` installs Carthage, XcodeGen and Tuist from the pinned
source commits under `$IDEV_HOME/xcode-tools`.

## What makes it run here

- `install.sh` pins Carthage 0.40.0 by its commit, resolves its pinned
  dependencies and applies `patches/`: Linux stand-ins for what Carthage takes
  from macOS (Launch Services type identifiers by extension, `copyfile`,
  CommonCrypto's SHA-256, `<mach-o/loader.h>` constants, KVC on
  `xcodebuild -showsdks -json`, `atexit_b`), the FoundationNetworking imports,
  one URLSession for the whole run (Linux Foundation crashes when a session is
  freed while its transfer handle is alive), Linux's `swift --version` output,
  and an empty device triple suffix read as no variant when an xcframework is
  updated in place.
- `bin/carthage` runs it with the xcode arm's `xcode/bin` first on PATH.
  `bin/xcrun` sends `xcodebuild` to the arm, `swift` to the private toolchain,
  `dwarfdump` to LLVM's, answers `simctl list` with one simulator per simulator
  SDK, and passes everything else to the arm's `xcrun`.
- The xcode arm does what Carthage asks of xcodebuild: `-list`,
  `-showBuildSettings`, `archive` of framework schemes, `build` for the
  simulator, `-showsdks -json` and `-create-xcframework`.
