---
name: idev
description: Build, run, sign, ship, and debug iOS apps on Linux with idev and xtool. Use for SwiftUI, Expo, React Native, NativeScript, Flutter, Kotlin Multiplatform, .NET for iOS, Rust, Capacitor, Ionic, or Cordova on a Linux host; for idev setup, doctor, next, update, config, devices, signing, TestFlight, App Store Connect, app icons, or the iPad screen viewer. Triggers on "idev", "xtool", "iOS on Linux", "run on my iPhone", "ship to TestFlight", "build the IPA", "Flutter iOS", "KMP framework", ".NET for iOS", "dotnet ios", "Rust iOS", "NativeScript", "Capacitor", "Cordova", "Ionic", "iPad screen", or a project containing xtool.yml, Cargo.toml, app.json, pubspec.yaml, a net*-ios .csproj, or an Xcode project.
---

# idev

idev is the native iOS build manager for Linux. It wraps xtool, the Darwin SDK,
description: Build, run, sign, ship, and debug iOS apps on Linux with idev and xtool. Use for SwiftUI, Expo, React Native, NativeScript, Flutter, Kotlin Multiplatform, .NET for iOS, Rust, Capacitor, Ionic, or Cordova on a Linux host; for idev setup, doctor, next, update, config, devices, signing, TestFlight, App Store Connect, app icons, or the iPad screen viewer. Triggers on "idev", "xtool", "iOS on Linux", "run on my iPhone", "ship to TestFlight", "build the IPA", "Flutter iOS", "KMP framework", ".NET for iOS", "dotnet ios", "Rust iOS", "NativeScript", "Capacitor", "Cordova", "Ionic", "iPad screen", or a project containing xtool.yml, Cargo.toml, app.json, pubspec.yaml, a net*-ios .csproj, or an Xcode project.

If `idev` is not installed:

```bash
curl -fsSL https://github.com/tekibo/idev/releases/latest/download/install.sh | sh
```

Start every session with:

```bash
idev next          # setup state and the exact next command
idev doctor        # the full diagnostic report
```

`idev next --json` and `idev doctor --json` are the machine-readable forms.

## Ground rules

- **Run `idev next` before assuming anything about the host.** It is read-only.
- **idev is self-contained.** Never install a system package and never run
  `sudo`. `idev system plan` reports the host floor; it does not install.
- **Auth state is read-only.** Use `idev auth status`; never log in, log out,
  rotate or rewrite the token. The user signs in through xtool only when needed.
- **Never ask for an Apple ID password, 2FA code, app-specific password, or API
  key in chat.** The user signs in through xtool or sets the ASC variables.
- **Xcode.xip is user-supplied.** idev never downloads it.
- **Never add ad-hoc signing.** xtool is the only signer and provisioner.
- **Do not create a new bundle ID without explicit approval.** The project's
  `ios.bundleIdentifier` is the App ID slot.
- **Long builds and tests run in the background.** Report progress; do not sleep
  in a loop.
- **No AUR and no package manager.** Swift, Python, Node, Ruby and the helper
  binaries come from `$IDEV_HOME`.
- **The root is relocatable.** After a move, run `idev repair`; use a bind mount
  only when a tool still needs the old hardcoded path.
- **The RN arm is protected.** Never route Expo or React Native through the
  generic `xcodebuild`, `xcbuild` or sweetpad path. Use `idev expo`, `idev rn`
  or `idev build`.
- Secrets stay out of commands, logs, docs, tests, and chat.

## Command map

| Task | Start with | Reference |
|---|---|---|
| Install or repair the toolchain | `idev next`, then the suggested `idev setup --base` or `idev repair` | [setup](references/setup.md) |
| Any project | `idev build`, `idev build --json` | [setup](references/setup.md) |
| Generic Xcode or CocoaPods | `idev xcodebuild`, `idev xcarchive`, `idev xcframework` | [setup](references/setup.md) |
| SwiftUI project | `idev swift run`, `idev device-run`, `idev ship` | [swiftui](references/swiftui.md) |
| Expo or bare React Native | `idev expo run:ios`, `idev rn run-ios` | [expo](references/expo.md) |
| Flutter | `idev flutter build`, `idev flutter ship` | [flutter](references/flutter.md) |
| NativeScript | `idev nativescript prepare`, `idev nativescript build` | [nativescript](references/nativescript.md) |
| Kotlin Multiplatform | `idev kmp` | [kmp](references/kmp.md) |
| .NET for iOS | `idev dotnet build`, `idev dotnet doctor` | [dotnet](references/dotnet.md) |
| Rust | `idev rust setup`, `idev rust build` | [rust](references/rust.md) |
| Godot | `idev godot setup`, `idev godot build` | [games](references/games.md) |
| Unity (external editor) | `idev unity doctor`, `idev unity build` | [games](references/games.md) |
| Capacitor, Ionic, Cordova | `idev capacitor build`, `idev cordova build` | [shells](references/shells.md) |
| Devices, install, launch, auth | `idev devices`, `idev auth status` | [devices](references/devices.md) |
| Apple TV install and tunnel | `idev tvos status`, `idev tvos install` | [devices](references/devices.md) |
| TestFlight, App Store Connect | `idev ship`, `idev asc` | [ship](references/ship.md) |
| iPad screen and control | `idev ipad-screen` | [ipad-screen](references/ipad-screen.md) |
| Updates and cleanup | `idev update apply --all`, `idev update clean` | [setup](references/setup.md) |
| Failures | `idev doctor`, `idev next` | [troubleshooting](references/troubleshooting.md) |

Do not guess a flag. Run `idev help <command>` or `idev <command> --help`;
the help tree documents every subcommand.

## Setup in one pass

```bash
idev next
idev system plan          # host-floor report; no packages, no sudo
idev setup --base         # private runtime and shared components
idev setup --runtime      # git, OpenSSL, libimobiledevice, usbmuxd, helpers
idev setup --xtool        # prebuilt xtool; --source for a maintainer build
idev runtime status       # private runtime components and versions
# put Xcode.xip somewhere, then:
idev sdk install /path/to/Xcode.xip
idev setup --apple-tools
idev setup --flow reactnative    # or flutter, kmp, dotnet, nativescript
idev setup --xcode               # generic Xcode and CocoaPods
idev doctor
```

`idev next` prints the one step that is actually missing. Do not run the whole
sequence blindly after a failure.

## Project workflows

- **SwiftUI:** `idev swift run` builds, installs, and launches. `idev ship
  --device` ships; `idev xcodeproj2xtool` converts an Xcode project.
- **Expo:** `idev expo run:ios` builds and launches. `idev expo start` runs Metro.
- **Bare React Native:** `idev rn run-ios`; `idev rn start` runs Metro.
- **Flutter:** `idev flutter build`; `idev flutter ship`.
- **NativeScript:** `idev nativescript prepare`, then `idev nativescript build`
  with the xcode arm; `idev nativescript doctor` reports the generator.
- **KMP:** `idev kmp` links the framework from Gradle's klibs.
- **.NET for iOS:** `idev dotnet build` builds NativeAOT for the simulator or
  device with the private SDK; `idev dotnet doctor` reports the workload.
- **Rust:** `idev rust setup` installs the private toolchain; `idev rust build`
  produces the simulator or device `.app`.
- **Capacitor, Ionic, Cordova:** `idev setup --flow shells`; `idev capacitor
  build`, `idev ionic build` or `idev cordova build` writes the iOS project and
  builds it with the xcode arm.

A project is detected by `xtool.yml`, `Cargo.toml`, `app.json`, `package.json`
with `@nativescript/core`, `pubspec.yaml`,
a Gradle Kotlin Multiplatform module, a `net*-ios` `.csproj`, or an Xcode
project. `idev build` routes a detected project to its arm; `idev build --json`
reports the kind and route without building. `idev project info --json` prints
the typed descriptor.

## Device and signing rules

- `idev devices --json` lists connected devices.
- `idev install-app --bundle <app> --bundle-id <id>` signs, installs, and launches.
- `idev launch-app --bundle-id <id>` launches an installed app.
- The installed identifier may be `XTL-<team>.<id>`; that is the signed installed
  value, not a new App ID.
- `idev auth status --json` reads the xtool account. idev auth is read-only:
  `idev auth migrate` moves the token and pairing records under
  `$IDEV_HOME/state`; `idev auth confirm` removes the backup. The user signs in
  through xtool directly only when needed; idev never signs in or out.

## When something fails

Run `idev next` first, then `idev doctor`. If the report names a host-floor item,
tell the user; idev does not install system packages. If the report names a
missing private component, run its `idev setup --<component>` step. For
source-pin conflicts, run `idev config migrate`. For a stale or unsupported
component, run `idev update check`.

Read [troubleshooting](references/troubleshooting.md) before retrying a command
that already failed twice.
