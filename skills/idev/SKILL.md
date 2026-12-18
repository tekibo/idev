---
name: idev
description: Apple development on Linux with idev - SwiftUI/xtool and Xcode apps, running, debugging and shipping, the Expo/React Native arm, installation and uninstallation, next/doctor, agent skills and the contained toolchain. Use for idev setup, IDEV_HOME, xcodebuild on Linux, shipping to TestFlight, device debugging, Apple TV, the iPad viewer, SourceKit-LSP, or an Expo/React Native project. Triggers on "idev", "xtool", "iOS on Linux", "run on my iPhone", "ship to TestFlight", "Expo iOS", "React Native iOS", "Apple TV app", "iPad screen", or a project with xtool.yml, Package.swift, .xcodeproj/.xcworkspace, or an Expo package.json.
---

# idev

idev is the contained Apple development toolchain on Linux plus an Expo/React
Native arm. It is a shell tree installed under one root, `$IDEV_HOME` (default
`~/.local/share/idev`); `idev` is the dispatcher over it.

Start with the state machine, not a guess:

```bash
idev next          # the install state and the exact next command
idev doctor        # the full read-only report
```

Both are read-only. `idev help` lists every command; `idev <command> --help`
shows the focused help.

## Ground rules

- **Never install a system package and never run `sudo`.** The installer probes
  what the host has, uses it in place, lists what is missing, and installs only
  the selected missing packages contained (`IDEV_CONTAIN="git zip"`).
- **Everything lives under `$IDEV_HOME`.** The one exception is Apple auth: the
  xtool token at `~/.config/xtool/data/XTLAuthToken` and the pymobiledevice3
  pairing records at `~/.pymobiledevice3`. idev never logs in, logs out or
  rewrites them. Sign-in is manual (`xtool auth`).
- **Xcode.xip is user-supplied.** idev never downloads Xcode.
- **xtool is the only signer and provisioner.** Never add ad-hoc signing.
- **Do not create or change a bundle ID without explicit approval.**
- **The RN/Expo arm is protected.** Never route Expo or React Native through
  the generic `xcodebuild` path; use `idev expo`, `idev rn` or the arm.
- **Upstream does the heavy lifting.** Prefer forwarding to the script in this
  tree over adding wrapper logic.

## Install and uninstall

```bash
./install.sh              # tree -> $IDEV_HOME, idev -> ~/.local/bin
idev setup                # the contained toolchain (install-toolchain.sh)
idev next                 # what is still missing
idev uninstall            # remove the root; Apple auth is kept
idev agents install       # the idev skill for coding agents
idev update check         # only exists when the release manifest is present
```

`idev setup` mirrors upstream's installer: system packages are probed first,
the AUR steps become pinned self-contained installs, and the Darwin SDK comes
from your own Xcode (`XCODE_XIP=/path/Xcode.xip idev setup`). Contained versions
of missing packages are selected with `idev setup --contain <package>`.

## Build, run, ship

```bash
idev build DIR --simulator        # upstream's project router (any known kind)
idev xcodebuild -project App.xcodeproj -scheme App build
idev ship --simulator             # build-only; installing needs macOS
idev ship --device TEAMID
idev ship --upload                # needs ASC_KEY_ID/ASC_ISSUER_ID/ASC_KEY_PATH
idev device-run --lldb
idev expo run:ios
idev rn run-ios
```

`idev build` forwards to upstream `tools/build-project`: xtool/SwiftUI,
Xcode projects, Expo and React Native, and the other upstream kinds. The
directory is positional.

## Devices, TV and iPad

```bash
idev devices
idev install-app --bundle App.app --bundle-id com.example.app
idev launch-app --bundle-id com.example.app
idev tvos pair
idev tvos status --json
idev tvos install --bundle App.app --bundle-id com.example.app
idev ipad-screen start --udid UDID
idev lsp
```

Apple TV operations use pymobiledevice3's userspace RemotePairing tunnel (no
root); `--tunnel UDID` uses an existing tunneld. iPad mirroring publishes a
loopback viewer through Tailscale Serve, so Tailscale must already be running
and signed in - idev never starts or configures it.

## The Expo arm

The Expo/React Native arm is `react-native/` at the tree root. It is the only
build system idev owns, and it shrinks as upstream's RN lane matures:
CocoaPods already runs upstream's lane, and each upstream adoption deletes the
matching part of ours. `./react-native/setup.sh` builds the engine;
`IDEV_EXPO=0 idev setup` skips it. Never patch xtool, Expo or React Native
sources from this arm - it is additive.

## Troubleshooting

Run `idev next` first, then `idev doctor`. A missing host package is listed
with the contained selection; a missing private component names its install
step. Do not retry a command that already failed twice before reading the
report.
