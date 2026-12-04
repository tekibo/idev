<p align="center">
  <img src="assets/icon.png" alt="idev icon" width="180">
</p>

<h1 align="center">idev</h1>

<p align="center">
  <strong>Build, run, and ship iOS apps from Linux.</strong><br>
  One self-contained CLI for SwiftUI, Expo, React Native, NativeScript, Flutter, Kotlin Multiplatform, .NET, Rust, Godot, Unity, and the Xcode ecosystems.
</p>

`idev` installs a private iOS toolchain under `~/.local/share/idev`. Everything
it needs — Swift, Python, Node, Ruby, git, the device tools, and the build
engines — lives there. It does not install system packages and never runs
`sudo`. Setup, diagnostics, devices, shipping, updates, and coding-agent support
come from one command.

> `1.0.0` is the self-contained base release. It is host-first when the host
> already has an adequate tool, and falls back to the private runtime under
> `IDEV_HOME`; no system package, compiler or `sudo` is used.

## What it does

- **Host-first, self-contained fallback.** idev probes the host and uses an
  adequate git, Python, Node, Ruby, Rust, .NET, clang, OpenSSL, helper or device
  tool without downloading a duplicate; the pinned private tree is the fallback.
  The host floor is Linux, glibc, `/bin/sh` with coreutils, and USB access.
  Move `IDEV_HOME` and repair; use a bind mount only as the fallback.
- **Auth that lasts.** The xtool Apple ID token and the pairing records are
  preserved across setup, update, repair and relocation. idev never logs you out.
- **One toolchain, separate arms.** The RN arm keeps idev's PIF and Swift Build
  engine; the xcode arm adds sweetpad Swift Build, `xcodebuild`, `xcarchive`,
  `xcframework`, Carthage, XcodeGen and Tuist; Flutter, KMP, .NET, Rust, NativeScript, the
  game shells and the other shells have their own arms. The RN arm is protected: Expo and React Native
  never route through the generic `xcodebuild`, `xcbuild` or sweetpad path, and
  the xcode arm never mutates the SDK view the RN arm overlays.
- **Know the next step.** `idev next` reads the host and prints what to run next.
  `idev doctor` shows the full report, including the host floor and the auth gate.
- **Real devices.** Build, sign, install, and launch on a USB iPhone or iPad;
  Apple TV install and launch use the root-free userspace tunnel.
- **Project-native.** Expo, React Native, NativeScript, Flutter, KMP, .NET, Rust,
  Godot, Unity, shells and SwiftUI projects stay ordinary apps; idev adds no
  project dependency. The Godot editor is installed on demand from Godot's
  pinned release; Unity is never installed or licensed by idev.
- **Agent-ready.** `idev agents install` adds the embedded skill to Claude Code
  and Codex. `next`, `doctor`, updates, and device state support `--json`.

## Get started

### With your agent

Paste this into Claude Code, Codex, or another coding agent:

```text
Set up idev on this machine: https://github.com/tekibo/idev. Follow the repository instructions and ask me before changing the host.
```

### By hand

```bash
curl -fsSL https://github.com/tekibo/idev/releases/latest/download/install.sh | sh
idev next
```

`idev next` walks through the remaining setup: the private runtime, the auth
state migration, `Xcode.xip`, the Darwin SDK, and project flows. The installer
verifies the release SHA-256 and writes `~/.local/bin/idev`; set
`IDEV_INSTALL_DIR` to change the destination.

### What you need

- Linux on `x86_64` or `aarch64` with glibc and `/bin/sh`.
- `Xcode.xip` downloaded from Apple.
- For device runs: a USB iPhone or iPad with Developer Mode enabled, and USB
  access already granted by the host.
- For the iPad viewer: Tailscale in userspace mode from `IDEV_HOME`; no system
  daemon and no `sudo`.

## Commands

| Task | Command |
|---|---|
| Setup state | `idev next`, `idev next --json` |
| Diagnostics | `idev doctor`, `idev doctor --json` |
| Setup | `idev setup --base`, `idev setup --flow <name>` |
| Relocate | `idev repair`, `idev doctor` |
| Host floor | `idev system plan` |
| Xcode and SDK | `idev xcode import`, `idev sdk install` |
| Any project | `idev build`, `idev build --json` |
| Generic Xcode | `idev xcodebuild`, `idev xcarchive`, `idev xcframework` |
| SwiftUI | `idev swift run`, `idev device-run`, `idev ship` |
| Expo | `idev expo run:ios`, `idev expo start` |
| React Native | `idev rn run-ios`, `idev rn start` |
| NativeScript | `idev nativescript prepare`, `idev nativescript build` |
| Flutter | `idev flutter build`, `idev flutter ship` |
| KMP | `idev kmp`, `idev kmp build-app` |
| .NET for iOS | `idev dotnet build`, `idev dotnet doctor` |
| Rust | `idev rust setup`, `idev rust build` |
| Godot | `idev godot setup`, `idev godot build` |
| Unity (external editor) | `idev unity doctor`, `idev unity build` |
| Capacitor, Ionic, Cordova | `idev capacitor build`, `idev ionic build`, `idev cordova build` |
| Xcode tools | `idev setup --xcode`, `idev setup --xcode-tools`, `idev carthage`, `idev xcodegen`, `idev tuist` |
| Devices | `idev devices`, `idev install-app`, `idev launch-app`, `idev tvos`, `idev simctl-remote` |
| Apple account (read-only) | `idev auth status`, `idev auth migrate`, `idev auth confirm` |
| iPad viewer | `idev ipad-screen start`, `idev ipad-screen status` |
| Ship | `idev ship`, `idev ship-mac`, `idev asc`, `idev ips-symbolicate` |
| Updates | `idev update check`, `idev update apply --all`, `idev update clean` |
| Agents | `idev agents install`, `idev agents status` |

`idev help` and `idev help <command>` document every option, including nested
subcommands.

### Build routing

`idev build` detects the current project (or `--project DIR`) and runs the
matching arm: xtool for SwiftUI, RN for React Native, Expo, Flutter, KMP,
.NET for iOS, Rust, Godot, Unity, Capacitor/Ionic, or Cordova. A KMP xtool app
(`xtool.env` with `KMP_GRADLE_ROOT`) routes to `idev kmp build-app --device`, so
the shared framework is linked before the app is built; it never falls through
to the generic xtool build. Unknown kinds and the generic xcode arm are refused
with a one-line reason.
`idev build --json` reports the detected kind and route without building;
`idev build --dry-run` prints the same route as text. Arguments after `--` are
passed to the arm.

## Updates

Paste this into your agent:

```text
Update idev on this machine to the latest version: https://github.com/tekibo/idev. Follow the update instructions in the repository and ask me before changing the host.
```

Or by hand:

```bash
idev update check
idev update apply --all
```

`update apply --all` verifies the release SHA-256, updates outdated components,
reconciles the manager, and refreshes an installed agent skill. Restart `idev`
after the manager changes. Auth state is never touched.

`idev update clean` lists update downloads and build caches, asks before removing
them, and keeps the SDK, auth, config, state, xips, and installed payloads. Use
`--dry-run` to inspect and `--yes` for non-interactive runs.

## Agents

`idev agents install` writes the embedded skill to `$IDEV_HOME/skills/idev` and
links it into `~/.claude/skills` and `~/.agents/skills`. The skill covers setup,
updates, cleanup, SwiftUI, Expo, React Native, NativeScript, Flutter, KMP, Rust, the xcode arm,
devices, shipping, the iPad viewer, and troubleshooting. `idev agents status`
reports a stale copy.

## Docs

- [Install and setup](docs/INSTALL.md)
- [Components](docs/COMPONENTS.md)
- [Verification matrix](docs/VERIFICATION.md)
- [Doctor](docs/DOCTOR.md)
- [Relocation and repair](docs/RELOCATION.md)
- [Uninstall](docs/UNINSTALL.md)
- [Agent usage](docs/AGENT-USAGE.md)
- [Shipping](docs/SHIPPING.md)
- [Upstream sync](docs/UPSTREAM.md)
- [Expo CLI playbook](docs/EXPO-CLI.md)
- [Coding standards](CODING_STANDARDS.md)
- [Glossary](GLOSSARY.md)
- [Decisions](docs/adr/)
- [Agent configuration](docs/agents/)

## Credits

`idev` builds on [omarchy-apple-dev](https://github.com/joshuaswarren/omarchy-apple-dev),
its x86sim fork pins, xtool, and the upstream Flutter, React Native, Kotlin
Multiplatform, .NET, Rust, NativeScript and shell toolchains. Their licenses remain their own.

## License

MIT. See [LICENSE](LICENSE).
