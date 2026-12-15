# Generic Xcode arm payload

This tree is the private generic Xcode arm. It is installed at
`$IDEV_HOME/xcode/arm` by `idev setup --xcode`; `idev xcodebuild` and
`idev xcbuild` invoke the wrappers in `bin/`.

- `linux-bin/xcodebuild`: xcodebuild on Apple's Swift Build through sweetpad's
  Linux CLI. The idev adaptation adds `IDEV_XCODE_DERIVED_DATA` as the default
  output root so a plain build stays inside `$IDEV_HOME`.
- `linux-bin/xcode-select`, `linux-bin/xcrun`: small Linux stand-ins kept for
  scripts that ask Xcode where it is.
- `swiftbuild/bin/ld`: clang's Darwin linker dispatcher.
- `swiftbuild/`: the Swift Build helper modules `xcodebuild` runs: build
  events, the build log, `.xctestrun` rewriting, package builds, Apple tool
  lines and provisioning answers.
- `tools/xcbuild.py`: the older ninja builder, used for Swift package
  directories and `XCODEBUILD_ENGINE=xcbuild`.
- `tools/xcframework.py`: `xcodebuild -create-xcframework`.
- `tools/xcodeproj2xtool.py`: the pbxproj parser shared with `xcbuild.py`.
- `tools/build-project`, `tools/buildproject/`: the upstream project entry
  point, kept in this arm so the xcode recipes and the arm share one payload.
- `bin/`: the arm wrappers. `_env` resolves the private root from the wrapper's
  own path, sets the arm's SDK view and XDG/temporary directories, and refuses
  when the private Python, Swift or SDK view is absent.

The SDK view is not in the payload. `idev setup --xcode` builds
`$IDEV_HOME/xcode/sdk-view` from the registered shared Darwin SDK: content is
symlinked read-only and the per-view files (`version.plist`, binary
`SDKSettings.plist`, per-platform `ibtool`, Swift bridging headers,
`Developer/usr/bin`) are materialized inside the view. The shared SDK is never
written.
