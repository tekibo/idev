# Two Swift Build front ends, not one merge

idev builds `swiftlang/swift-build` and drives it from its PIF engine for React Native and Expo. Upstream installs sweetpad's Linux CLI on top of Swift Build for generic Xcode projects. The two are not interchangeable: upstream's RN-on-Swift-Build path is still in progress, and its own front end still uses `xcbuild.py` for RN.

The `xcode` component therefore installs sweetpad, `linux-bin`, `xcbuild.py`, `xcarchive` and `xcframework` in its own root. The RN component keeps its `SWBBuildService`, `expo-build-bin`, `xcodebuild` shim and environment. The xcode arm gets its own SDK view and does not mutate the SDK the RN arm overlays. Unification — one engine, two front ends — is a later research item gated on upstream finishing RN support and on RN parity evidence.

## Consequences

- Swift Build is installed twice at first; disk use grows.
- The `xcodebuild` name collision is solved by command namespacing, not `PATH`.
- A generic Xcode change cannot break RN.
