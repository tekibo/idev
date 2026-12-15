---
name: idev
description: Build, run, sign, ship, and debug iOS apps on Linux with idev and xtool. Use for SwiftUI, Expo, React Native, NativeScript, Flutter, Kotlin Multiplatform, .NET for iOS, Rust, Capacitor, Ionic, or Cordova on a Linux host; for generic Xcode and CocoaPods projects; for idev setup, doctor, next, runtime, update, config, repair, or uninstall; for devices, Apple TV, iPad screen, signing, provisioning, TestFlight, or App Store Connect; and for xtool, the Darwin SDK, simview, machoload, or the sdk-free scripts. Triggers on "idev", "xtool", "iOS on Linux", "run on my iPhone", "ship to TestFlight", "build the IPA", "Flutter iOS", "KMP framework", ".NET for iOS", "dotnet ios", "Rust iOS", "NativeScript", "Capacitor", "Cordova", "Ionic", "iPad screen", "Apple TV app", or a project containing xtool.yml, Cargo.toml, app.json, pubspec.yaml, project.godot, a net*-ios .csproj, a Capacitor/Cordova config, or an Xcode project.
---

# idev

idev is the native iOS build manager for Linux. It wraps xtool, the Darwin SDK,
the private toolchains, and each framework arm behind one CLI, and keeps every
runtime dependency under `$IDEV_HOME` (default `~/.local/share/idev`).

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
  bundle identifier is the App ID slot.
- **Long builds and tests run in the background.** Report progress; do not sleep
  in a loop.
- **No AUR and no package manager.** Swift, Python, Node, Ruby and the helper
  binaries come from `$IDEV_HOME` or an adequate host tool.
- **The root is relocatable.** After a move, run `idev repair`; use a bind mount
  only when a tool still needs the old hardcoded path.
- **The RN arm is protected.** Never route Expo or React Native through the
  generic `xcodebuild`, `xcbuild` or sweetpad path. Use `idev expo`, `idev rn`
  or `idev build`.
- Secrets stay out of commands, logs, docs, tests, and chat.

## Command map

| Area | Commands | Reference |
|---|---|---|
| Install, setup, updates | `setup`, `next`, `doctor`, `system plan`, `runtime`, `config`, `repair`, `update`, `uninstall`, `agents`, `xcode`, `sdk`, `auth` | [setup](references/setup.md) |
| Build routing | `build`, `project`, `new` | [setup](references/setup.md) |
| Generic Xcode arm | `xcodebuild`, `xcbuild`, `pod`, `lsp`, `xcarchive`, `xcframework`, `carthage`, `xcodegen`, `tuist` | [xcode](references/xcode.md) |
| SwiftUI and xtool | `swift`, `ship`, `ship-mac`, `device-run`, `compile-app-icon`, `xcodeproj2xtool` | [swiftui](references/swiftui.md) |
| Expo and React Native | `expo`, `rn`, `ios`, `start` | [expo](references/expo.md) |
| Flutter | `flutter` | [flutter](references/flutter.md) |
| Kotlin Multiplatform | `kmp` | [kmp](references/kmp.md) |
| .NET for iOS | `dotnet` | [dotnet](references/dotnet.md) |
| Rust | `rust` | [rust](references/rust.md) |
| Godot and Unity | `godot`, `unity` | [games](references/games.md) |
| Capacitor, Ionic, Cordova | `capacitor`, `ionic`, `cordova` | [shells](references/shells.md) |
| NativeScript | `nativescript` | [nativescript](references/nativescript.md) |
| Devices and tunnels | `devices`, `install-app`, `launch-app`, `uninstall-app`, `tvos`, `device-run`, `tailnet-tunnel` | [devices](references/devices.md) |
| iPad screen | `ipad-screen` | [ipad-screen](references/ipad-screen.md) |
| Delivery and signing | `ship`, `ship-mac`, `asc`, `provision-dev`, `sign-dev` | [ship](references/ship.md) |
| Remaining tools | `xtool`, `xtool-mp`, `ds`, `sdk`, `simview`, `machoload`, `sdk-free`, `tomacco`, `host-manifests`, `ips-symbolicate` | [tools](references/tools.md) |
| Failures | `idev doctor`, `idev next` | [troubleshooting](references/troubleshooting.md) |

Do not guess a flag. Run `idev help <command>` or `idev <command> --help`;
the help tree documents every subcommand.

## Project detection

`idev build` detects the project kind and routes it to its arm:

- `xtool.yml` -> SwiftUI/xtool, or KMP when `xtool.env` sets `KMP_GRADLE_ROOT`
- `package.json` with `expo` -> Expo; with `react-native` -> React Native
- `package.json` with `@nativescript/core` -> NativeScript
- `package.json` with Capacitor/Cordova markers -> shell arm
- `pubspec.yaml` -> Flutter
- Gradle settings plus a KMP module -> Kotlin Multiplatform
- `net*-ios` `.csproj` -> .NET for iOS
- `Cargo.toml` (or `src-tauri/Cargo.toml`) -> Rust
- `project.godot` -> Godot; `ProjectSettings/ProjectVersion.txt` -> Unity
- `.xcodeproj` or `.xcworkspace` -> generic Xcode arm

`idev build --json` or `--dry-run` reports the kind and route without
building. `idev project info --json` prints the typed descriptor.
React Native and Expo projects never route to the xcode arm.

## Setup in one pass

```bash
idev next
idev system plan          # host-floor report; no packages, no sudo
idev setup --base         # private runtime and shared components
idev setup --xtool        # prebuilt xtool
idev xcode import /path/to/Xcode.xip
idev sdk install /path/to/Xcode.xip
idev setup --apple-tools
idev setup --flow reactnative    # or flutter, kmp, dotnet, rust, nativescript, games, shells
idev setup --xcode               # generic Xcode arm and CocoaPods
idev doctor
```

`idev next` prints the one step that is actually missing. Do not run the whole
sequence blindly after a failure.

## Device and signing rules

- `idev devices --json` lists connected devices.
- `idev install-app --bundle <app> --bundle-id <id>` signs, installs, and launches.
- `idev launch-app --bundle-id <id>` launches an installed app.
- The installed identifier may be `XTL-<team>.<id>`; that is the signed
  installed value, not a new App ID.
- `idev auth status --json` reads the xtool account. `idev auth migrate` moves
  the token and pairing records under `$IDEV_HOME/state`; `idev auth confirm`
  removes the backup.

## When something fails

Run `idev next` first, then `idev doctor`. If the report names a host-floor item,
tell the user; idev does not install system packages. If it names a missing
private component, run its `idev setup --<component>` step. For source-pin
conflicts, run `idev config migrate`. For a stale component, run
`idev update check`.

Read [troubleshooting](references/troubleshooting.md) before retrying a command
that already failed twice.
