# `idev doctor`

`idev doctor` inspects the host floor, the private runtime, the auth state, the
arms, and the current project. It is read-only.

## Output

Text output groups checks by class and prints `ok`, `WARN`, or `FAIL`, followed
by the next command. `idev doctor --json` is the stable machine-readable form.

The top-level fields are:

| Field | Meaning |
|---|---|
| `version` | CLI version |
| `home` | `$IDEV_HOME` |
| `distro` | host distribution name |
| `host_floor` | `host`, `distro`, `ok`, and the host-floor `checks` (omitted with `--private`) |
| `checks` | every host, private, and project check |
| `summary` | counts by status |

Each check includes `id`, `class`, `status`, `fixable_by`, `detail`, `hint`,
`critical`, and `version` when the tool reports one. The legacy `manager` and
`system_plan` fields are gone: there is no package plan to report. The Node and Python checks print the version reported by the selected
provider; host links use the host path. The pymobiledevice3 venv is always
private.

## What it checks

| Area | Examples |
|---|---|
| Host floor | Linux, architecture, glibc, `/bin/sh`, coreutils, USB access |
| Host tools | `host.git`, `host.python3`, `host.node`, `host.ruby`, `host.rustc`, `host.cargo`, `host.dotnet`, `host.java`, `host.clang`, `host.openssl`, `host.make`, `host.zip`, `host.rsync`, `host.jq`, `host.file`, `host.ideviceinfo`, `host.usbmuxd`, `host.flutter`, `host.godot`, `host.unity` with path and version |
| Provider | `provider.node`, `provider.python`, `provider.ruby`, `provider.runtime`, `provider.rust`, `provider.dotnet`, `provider.lsp`, `provider.swift`: selected `host` or `private` |
| Private runtime | Swift, Node (with its version), Python, Ruby, git, OpenSSL, libimobiledevice, usbmuxd, prebuilt helpers (fallback; skipped when the host provider is selected) |
| Auth state | xtool token, token hash, pairing records, `idev auth status` |
| Shared toolchain | xtool, pymobiledevice3, CocoaPods, rcodesign, ipsw |
| Native runtime | `private.runtime`, `private.git`, `private.openssl`, `private.libimobiledevice`, `private.usbmuxd`, `private.helpers` |
| Device transport | `private.usbmuxd_socket`: host socket, private socket, or a WARN that no daemon is running |
| Apple tooling | Darwin SDK, `actool`, OAM |
| Arms | RN, xcode, xcode-tools, Flutter, KMP, dotnet, rust, games, shells |
| iPad viewer (optional) | userspace Tailscale, viewer script, device transport |
| Project | project kind, bundle ID, and build files |

The private Node check runs `$IDEV_HOME/node/bin/node --version` and reports that
version in text and JSON. A missing executable, or one that differs from the
lock pin, fails the check with the expected path.

`private.dotnet` runs `$IDEV_HOME/dotnet/sdk/dotnet --version` and reports the
SDK version plus the recorded iOS workload. A missing SDK, workload record,
startup hook, or Xcode.app stand-in is a WARN with the `idev setup --flow dotnet`
hint; the arm is optional and does not fail the whole doctor.

`private.shells` runs the installed Capacitor and Cordova CLIs on the private
Node and reports their versions from `$IDEV_HOME/shells`. A missing payload or
CLI is a WARN with the `idev setup --flow shells` hint. A shell project also
gets `project.capacitor_cli`/`project.cordova_cli` and `project.ios_project`
checks; the latter is optional until `add`/`prepare` writes the iOS project.

`private.flutter` reports the payload and the external Flutter SDK found on
`PATH` or in `FLUTTER`. A missing SDK is a WARN with the install hint (idev does
not bundle it). A missing shared CocoaPods layer or xcode arm is reported in the
detail: pod-only plugins need them, but an app without such plugins still
builds.

`private.rust` reports the private rustc version and the installed
`aarch64-apple-ios` / `aarch64-apple-ios-sim` targets. It is optional on hosts
without a Rust project; `idev rust setup` installs the toolchain.

`private.godot` reports the pinned Godot editor and iOS export template under
`$IDEV_HOME/games`. A missing editor or template is a WARN on hosts without a
Godot project; `idev godot setup` installs them. A recorded version that differs
from the `sources.lock` pin is also a WARN.

`private.unity` resolves the external editor from `UNITY_EDITOR` or
`~/Unity/Hub/Editor/<version>/Editor/Unity` and reports the project version and
iOS Build Support. A missing editor is a WARN with the external prerequisite;
idev never installs or licenses Unity.

`private.pymobiledevice3` runs the private venv CLI and reports its version.
`private.tvos_tunnel` checks the same venv for the no-root `--remotepairing`
userspace transport, probes `IDEV_TUNNELD` (default `127.0.0.1:49151`) and
counts the private RemotePairing records. A missing venv is `missing` with the
expected path and the `idev setup --pymobile` hint; an older CLI without the
userspace flags is `missing` with the pin. `private.tvos_device` performs a
one-second bonjour browse and is `ok` when a RemotePairing identifier answers,
else `WARN` with the pairing/tunneld options. Neither check starts a tunnel or
a daemon, and neither changes pairing state.

`private.pod` runs the private wrapper and reports the installed Ruby and
CocoaPods versions next to the pin.

`private.nativescript` reports the NativeScript payload, private Node, Python,
pod wrapper, the CocoaPods `xcodeproj` gem, the xcode arm and the metadata
generator. The arm is optional; a missing prerequisite is a WARN with the
`idev setup --flow nativescript` or `idev nativescript setup --generator`
hint. The check version is the pinned `NativeScript/ios` commit, and a built
generator shows the first line of its `provenance.txt` (source and compiler).

`private.multi_platform` compares the registered SDK's
`darwin-sdk-version.txt` with
`epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`, lists the missing platforms
out of the nine a full SDK ships, and checks `actool` in every platform's
`Developer/usr/bin`. A base SDK or a slim SDK without tvOS/watchOS/visionOS is
a WARN with the `idev sdk build <Xcode.xip> <outdir> --install` command; the
phase is optional and never fails the host floor.

`private.kmp` checks `$IDEV_HOME/kmp/build-framework.sh` and `build-app.sh`,
then runs `java -version` and reports the JDK. A missing JDK is a `WARN`
fixable by the user: the JDK on `PATH` and the project's Gradle wrapper are the
only external Kotlin Multiplatform prerequisites, and idev never installs
either. The check is optional until `idev setup --flow kmp` installs the arm.

`private.xcode_arm` runs `sweetpad --version` and checks the arm commands at
`$IDEV_HOME/xcode/bin`; its version is the sweetpad pin. `private.xcode_sdk_view`
reports `$IDEV_HOME/xcode/sdk-view`, the shared SDK it was built from, and
whether `version.plist` and `Developer/usr/bin/xcodebuild` are present. A host
with the arm but no Darwin SDK shows the view as missing with the expected path;
`idev doctor` is read-only and never creates it. `private.xcode_packaging`
reports the `xcodebuild` path used for `archive`/`-exportArchive` and the
`tools/xcframework.py` path; a missing packager is a WARN on an otherwise
installed arm.

`private.carthage`, `private.xcodegen` and `private.tuist` run each wrapper from
`$IDEV_HOME/xcode-tools/bin` and report its version next to the source pin. The
hint is `idev setup --xcode-tools`.

## Host floor

`idev system plan` reports the host floor:

- Linux `x86_64` or `aarch64`
- glibc
- `/bin/sh` and coreutils
- USB access for a connected device

It does not print a package command and it never runs `sudo`. A missing item is
a host problem, not an idev install step. `idev setup` stops before writing when
a floor item is missing.

## Native runtime

The doctor probes each private runtime wrapper with the runtime environment:

- `private.git` runs `git --version`
- `private.openssl` runs `openssl version`
- `private.libimobiledevice` runs `ideviceinfo --version`
- `private.usbmuxd` runs `usbmuxd --help`
- `private.helpers` probes `zip`, `rsync`, `make`, `file` and `jq`

All five are critical. A missing runtime reports the expected
`$IDEV_HOME/runtime` path and the `idev setup --runtime` command. `private.xtool`
runs `xtool --version` and fails when the output does not contain the
`sources.lock` pin.

`private.usbmuxd_socket` is a WARN when neither `/var/run/usbmuxd` nor a private
socket exists. The private `usbmuxd` binary is installed but not started:
`idev devices` prefers the host daemon and fails closed with the socket path
instead of starting a second daemon. Run `idev runtime usbmuxd` in another
terminal when the host has no daemon.

## Auth gate

The doctor reads `idev auth status --json` and compares the account, team and
expiry with the recorded state. It warns before setup, update, repair or a
relocation would touch the token. A changed token hash, a missing state target
or a dangling auth link is a `FAIL` with the expected path.

The reusable gate is `/tmp/opencode/idev-auth-gate.sh` (transient, not
committed). It creates a fixture `HOME` and `IDEV_HOME` with a token and pairing
records, hashes both, runs setup, update, repair and a relocation against the
sandbox, and asserts the hashes and `idev auth status --json` account, team and
expiry are unchanged. It also covers missing-root, missing-state, stale-link and
read-only-login failures.

Run the same gate by hand against the real token before and after a release:

1. Record `idev auth status --json` and `sha256sum ~/.config/xtool/data/XTLAuthToken`
   plus the pymobiledevice3 `*.plist` hashes.
2. Run `idev setup --base`, `idev update check`, `idev auth migrate`, then move
   `$IDEV_HOME` and run `idev repair`.
3. Assert the status fields and every hash are unchanged and that no login
   prompt appears. Do not copy the real token into a sandbox or into a report.
4. Run `idev auth confirm` only after the comparison passes.

## Exit codes

`0` when no critical check is missing; `1` when a critical check fails. `WARN`
lines are advice.

## Next

`idev next` is the shorter setup view: it prints only the steps and the one
command to run next. A missing host-floor item shows as `idev system plan`, not
a package command. Use it before retrying a failed command.
