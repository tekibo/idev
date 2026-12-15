# Flutter

```bash
idev setup --flow flutter
idev setup --xcode            # pod-only plugins
idev setup --cocoapods
idev flutter setup
idev flutter build
idev flutter ship
idev flutter build --dry-run  # print the exact command
```

`idev flutter setup` builds the Linux-hosted iOS `gen_snapshot` from the Dart
revision the installed Flutter SDK pins. idev does not bundle Flutter: install
the SDK and put `flutter` on `PATH`, or set `FLUTTER`. `build` runs the Flutter
build with the Darwin SDK, the private runtime, Python and the shared CocoaPods
layer. `ship` signs and ships the app. Simulator builds are refused; the arm is
device-only. `--dry-run` works on `setup`, `build` and `ship`.

Useful environment:

- `DARWIN_SDK_BUNDLE` is set by the manager.
- `IDEV_HOME` is set by the manager.
- The Dart work cache stays under `$IDEV_HOME/cache/flutter`.
- `WEAK_FRAMEWORKS` (default `SwiftUICore`) and `WEAK_IMPORTS` control the
  post-link weak load/import rewrite.

Pod-only plugins need the shared CocoaPods layer (`idev setup --cocoapods`)
and the xcode arm (`idev setup --xcode`); they never use the RN arm or a
system `pod`. Runner resources and app extensions are packaged from the Xcode
project's own phases; resources go to the bundle root and keep only their
`X.lproj` directory.

For the no-Xcode path:

```bash
idev sdk-free setup
idev sdk-free flutter-build --debug /path/to/app
idev sdk-free ship /path/to/app
```

`sdk-free` is experimental. Its sysroot lives under `$IDEV_HOME/sdk-free`.

## Rules

- The Flutter SDK is external; idev installs the payload, not the SDK.
- A real Flutter build needs the Flutter SDK and a project. `idev next` shows
  whether the flow is installed.
- `idev doctor` reports the payload, the SDK when found, and the CocoaPods /
  xcode layers as `private.flutter`.
- No system Ruby, Node or LLVM package is required.
