# one - the One framework arm

[One](https://github.com/onejs/one) is a cross-platform framework: React on its
own engine, compiled to native apps (UIKit/SwiftUI on iOS, AppKit on macOS,
Material 3 on Android, GTK on Linux) or to the web. It is not Apple-only, so it
is installed globally, not into `IDEV_HOME`:

| Piece | Default | Size (One 3.15.1) |
|---|---|---|
| `one` CLI | `~/.local/bin/one` (`ONE_CLI_PREFIX`) | 181 MB |
| native compiler + runtimes | `~/.one/native` (`ONE_HOME`) | 22 MB compiler, 170 MB per iOS runtime slice (~565 MB unpacked) |
| Bun AOT cache | `~/builders/cache/bun-aot-programs` | ~128 MB template per SDK |
| `one` framework package | the app's `node_modules` | 91 MB unpacked |

The Xcode SDK is already provided by idev. Android and web targets work with
One's own Linux support; this arm is about iOS.

## Install

```
one/setup.sh            # installs the CLI if missing, reports the rest
one/setup.sh --check    # report only
```

Or through the dispatcher: `idev one setup`.

## Commands

| Command | What it runs |
|---|---|
| `one/build.sh [--device] [--out DIR] [PROJECT]` | `one build --target ios-simulator` (default) or `ios` |
| `one/dev.sh [--device UDID] [PROJECT]` | `one dev --target ios-simulator`: build, install, hot reload |
| `one/device.sh [--udid UDID] [--lldb] [PROJECT]` | device build, `xtool install/launch`, optional LLDB attach |
| `one/release.sh [PROJECT] --build-number N --archive-only\|--export-only\|--upload\|--install-device UDID` | One's own release flow |
| `one/ship.sh [--upload] [--app APP] [PROJECT]` | idev signing, IPA packaging, validation, upload |
| `one/cli.sh env` | the arm's environment: `eval "$(idev one env)"` |

`tools/build-project DIR` and `idev build DIR` detect a One project
(`package.json` with a `one` dependency) and call `one/build.sh`.

## How it works

One's iOS build is not an Xcode-project build. It links a prebuilt iOS runtime
(arm64 Mach-O objects) with `clang++`, compiles app Swift/ObjC with `swiftc`,
and embeds a Bun AOT program in the executable's `__TEXT,__bun` section. The
only Mac assumptions are host checks and the Darwin command-line tools. The arm
answers them without changing One's tree:

| One expects | The arm supplies |
|---|---|
| an Apple Silicon Mac host (`process.platform`/`arch`) | `one/preload.js` (loaded through `BUN_OPTIONS --preload`); both are writable properties in Bun |
| Bun's compile target being the host | `BUN_OPTIONS --target=bun-darwin-arm64`, so the Linux Bun writes into a Mach-O template (without it Bun reads the template as ELF and fails) |
| `xcrun` (SDK paths, clang, swiftc, actool, ibtool, nm, dwarfdump, strip, dsymutil, simctl) | `one/bin/xcrun` and its helpers; `one/bin` is first on PATH |
| `xcodebuild -version` reporting the runtime's Xcode (27.2) | `one/bin/xcodebuild` (other actions go to `linux-bin/xcodebuild`) |
| `codesign` | `one/bin/codesign` on rcodesign (ad-hoc by default) |
| `plutil`, `sw_vers`, `open` | `one/bin/plutil`, `one/bin/sw_vers`, `one/bin/open` |
| the runtime's `2-prepare-image` (a macOS arm64 binary) | `one/tools/prepare-image.py` (Pillow), redirected by the preload |
| `simctl list/bootstatus/install/launch` | `one/bin/simctl` on x86Sim (`x86sim install`, `x86sim launch`) |

## Known gaps

Nothing in this arm has been run on Linux yet. The pieces that are known to be
shaky, in order:

- **Bun revision**: One 3.15.1's `one-linux-x64` is Bun `1.4.5-canary.1+a62cc2856`;
  the iOS simulator runtime requires `1.4.6-canary.1+f5e8f6286`. One's
  `readAppleRuntime` refuses the mismatch. It clears when One ships a Linux CLI
  on the runtime's Bun (or the runtime is rebuilt for the CLI's).
- **`--export-only` / `--upload`**: One's release export runs
  `xcodebuild -exportArchive` with distribution signing. The Xcode arm
  (`swiftbuild/install.sh`) is needed for that; `one/ship.sh` is the route that
  avoids it.
- **`dyld_info`**: not available on Linux. A build that has to link a deferred
  Apple framework stops with a clear message.
- **Image tool parity**: `prepare-image.py` mirrors `ios-app-image.swift`, not
  byte for byte.
- **LLDB attach**: `one/device.sh --lldb` stages the app for
  `device-run.sh --attach`; the attach path itself is the proven one there.
- **Signing**: ad-hoc signing is best effort for the simulator. Device installs
  are signed by xtool.

## Files

- `env.sh` - PATH, `BUN_OPTIONS`, `ONE_HOME`, the SDK.
- `preload.js` - the host answer and the image-tool redirect.
- `bin/` - the Darwin tool shims.
- `tools/macho.py` - `dwarfdump --uuid` and `nm -m` in Apple's format.
- `tools/prepare-image.py` - the Linux image tool.
- `setup.sh`, `build.sh`, `dev.sh`, `device.sh`, `release.sh`, `ship.sh`, `cli.sh`.
