# Shipping

`idev ship` is the xtool SwiftUI delivery path. React Native projects route
through the RN arm (`idev rn build-ios`) for `--xcarchive` and `--simulator`.
`idev xcarchive` packages any built `.app`; `idev ship-mac` covers macOS. Expo
keeps its own engine: `idev ship` refuses Expo projects instead of routing them
through the generic xtool path.

## `idev ship`

```bash
idev ship                                  # build, sign with the TEST identity, validate
idev ship --device                         # device layout, no signing
idev ship --device TEAMID                  # fill the team-prefix placeholders
idev ship --simulator                      # simulator layout, install into a booted simulator
idev ship --xcarchive                      # also write xtool/<App>.xcarchive
idev ship --xcarchive dist/App.xcarchive   # custom archive path
idev ship --upload                         # App Store identity, then upload
TRIPLE=arm64-apple-tvos idev ship --device # another platform
```

| Flag / variable | Effect |
|---|---|
| `--upload` | Sign with the App Store Connect identity and upload. Needs `ASC_KEY_ID`, `ASC_ISSUER_ID`, and `ASC_KEY_PATH`; it fails before the build when one is absent. |
| `--device [TEAMID]` | Build the device app layout for a later `xtool install`. With a team ID, `$(...)` team prefixes are filled first. The path calls `asc.py stamp-sdk` so the Mach-O SDK field is the real SDK, not the deployment target. |
| `--simulator` | Build the same layout for `arm64-apple-ios-simulator` (or the simulator `TRIPLE`) and install it into a booted simulator. It never boots one and never fakes a launch. |
| `--xcarchive [PATH]` | Package `Products/Applications/<App>.app`, `dSYMs/*.dSYM`, and the root `Info.plist` for Xcode Organizer and `altool`. Combinable with `--upload`. |
| `TRIPLE` | Build another target, for example `arm64-apple-tvos`, `arm64_32-apple-watchos`, or `arm64-apple-xros`. The icon platform then comes from the built app. |
| `SIM_MAC` | `ssh` target of a Mac with Xcode. `--simulator` installs into the booted simulator there when no local `xcrun` simulator exists. |
| `BUILD_NUMBER` | `CFBundleVersion`; default UTC `yyyymmddHHMM`. |
| `CONFIGURATION` | Build configuration; default `release`. |
| `XCODE_VERSION`, `XCODE_BUILD` | Stamp `DTXcode` when the SDK came from a `.xip`. |

`--device` and `--simulator` cannot be combined with `--upload` or
`--xcarchive`; a device and a simulator build are also mutually exclusive.

With the multi-platform SDK, `TRIPLE` builds through `idev xtool-mp` (the
x86sim pin). `compile-app-icon.sh` reads the built app's
`CFBundleSupportedPlatforms`, so a tvOS app compiles its `.brandassets` with
`--target-device tv`. `asc.py stamp-sdk` selects the same platform's SDK
(AppleTVOS, WatchOS or XROS) instead of writing the iPhoneOS sdk field into a
non-iOS Mach-O. Apple TV install/launch remains device-gated; watchOS and
visionOS are build and sign only.

On a plain Linux host there is no CoreSimulator. `idev ship --simulator`
still builds and lays out the app, then exits nonzero (`ship.sh` exit 3) with
the exact reason and keeps the build. The row is **build-only** until a booted simulator is
reachable locally or through `SIM_MAC`. A real device install and an upload
are **device/credential-gated**; neither is reported as verified offline.

## React Native delivery

```bash
idev rn build-ios                              # device build, RN CLI unchanged
idev rn build-ios --xcarchive                  # device archive, ios/build/<App>.xcarchive
idev rn build-ios --xcarchive dist/App.xcarchive
idev rn build-ios --simulator                  # simulator layout through the same engine
idev rn build-ios --simulator --xcarchive      # archive the simulator product
idev ship --xcarchive                          # same RN path for an RN project
```

The delivery flags are consumed by `idev`; the RN CLI, PIF engine, Expo
adapter and install path see the same arguments and environment as before.
`IDEV_RN_PLATFORM=iphonesimulator` drives the engine's run destination and
`Build/Products/<configuration>-iphonesimulator`; device builds leave it unset
and produce the byte-identical `iphoneos` PIF. `--xcarchive` runs the
apple-tools `xcarchive` helper on the private Python after the RN build and
includes the build's `*.dSYM` bundles. Plain `idev ship` on an RN project is a
device build; `--upload` and `--device` are refused because signing and install
stay with the RN/xtool path.

A real simulator build is **build-only** on a plain Linux host: it needs the
Darwin SDK view and simulator slices from the project's pods. The engine
wiring and archive packaging are proven with a synthetic product; no launch is
claimed.

## `idev xcarchive`

```bash
idev xcarchive build/App.app --dsym build/dSYMs -o dist/App.xcarchive
```

The packager is the apple-tools `tools/xcarchive` payload and runs on the
private Python. It validates the app bundle, copies it below
`Products/Applications/`, copies each dSYM below `dSYMs/`, and writes an XML
`Info.plist` with `ArchiveVersion`, `CreationDate`, `Name`, `SchemeName`, and
`ApplicationProperties` (path, bundle identity, versions, architectures,
icons, and signing metadata when present). `--creation-date` or
`SOURCE_DATE_EPOCH` makes the archive reproducible. Replacement is atomic; a
failed run leaves an existing archive intact.

## `idev ship-mac`

`idev ship-mac [--notarize]` builds a macOS `.app` from the current SwiftPM
package, bundles resources and extensions, signs with the Developer ID in
`DEVELOPER_ID_DIR`, and optionally notarizes and staples. It uses
`DARWIN_SDK_BUNDLE` and the private Python and `rcodesign`. Notarization
needs the same App Store Connect key variables as `--upload`.

## `idev xcodebuild`

`idev xcodebuild` is the generic xcode arm's front door. It refuses React
Native and Expo projects before any build starts and points them at `idev rn`
or `idev expo`. On a host without the xcode arm it fails with the expected
`$IDEV_HOME/xcode/bin/xcodebuild` path.

## `idev simctl-remote`

`idev simctl-remote [app dir]` builds an xtool-style simulator app and drives
a Mac's Simulator over `ssh`: it installs, launches, and screenshots on
`SIM_MAC`. It requires the Arch chroot runner named by `ARCHRUN`; it is not
part of the self-contained setup.

## `idev tomacco`

`idev tomacco status|enable DIR|disable|launch` registers a separately
installed Tomacco 1.0.0 frontend by pinned binary hash. idev never downloads
or starts it during setup and adds no auth path.
