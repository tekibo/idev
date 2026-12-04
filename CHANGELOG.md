# Changelog

## Unreleased — 1.0 target

- Host floor: `idev system plan` reports Linux, glibc, `/bin/sh` with
  coreutils, and USB access. The package-plan and package-apply flow is
  removed; `idev setup` writes only under `$IDEV_HOME` and stops before writing
  when a floor item is missing.
- Self-contained runtime: every dependency lives under `$IDEV_HOME`; no system
  packages and no `sudo`. The host floor is Linux, glibc, `/bin/sh` with
  coreutils, and USB access.
- Portable runtime: Swift, Python, Node, Ruby, git, OpenSSL, libimobiledevice,
  usbmuxd and the prebuilt helpers. CocoaPods runs on Homebrew portable Ruby
  3.4.6 with a pinned `gems.lock`.
- Native runtime: `idev setup --runtime` installs a prebuilt musl tree from
  pinned Alpine packages under `$IDEV_HOME/runtime`, with private `git`,
  `openssl`, `idevice*`, `usbmuxd`, `zip`, `unzip`, `rsync`, `make`, `file` and
  `jq`. `idev runtime status` reports each component; `idev devices` uses the
  private clients and the host usbmuxd socket. The private usbmuxd is opt-in
  (`idev runtime usbmuxd`) and never starts automatically.
- Prebuilt xtool: `idev setup --xtool` installs the release archive for the
  host architecture and checks `xtool --version` against the pin. The archive is
  blocked in the release manifest until `xtool-linux-{amd64,arm64}.tar.gz` are
  published; the source build remains as `idev setup --xtool --source`.
- Separate arms: the RN arm keeps idev's PIF and Swift Build engine; the xcode
  arm adds sweetpad Swift Build, `xcodebuild`, `xcarchive`, `xcframework`,
  Carthage, XcodeGen and Tuist; .NET, Rust and the shells get their own arms.
- Apple auth state is preserved across setup, update, repair and relocation.
  The token and pairing records move into `$IDEV_HOME/state` behind a
  symlink/bind mount; idev never logs in, logs out or rotates them.
- New commands: `idev build`, `idev xcodebuild`, `idev xcarchive`,
  `idev xcframework`, `idev ship-mac`, `idev ips-symbolicate`,
  `idev simctl-remote`, `idev tailnet-tunnel`, `idev tomacco`.
- Public engineering docs: `CODING_STANDARDS.md`, `GLOSSARY.md`, `docs/adr/`,
  `docs/UPSTREAM.md` and `docs/EXPO-CLI.md`. `docs/internal/` is retired.
- Pins: apple-dev `32ec8dc`, xtool `7cc56c3` for the base, portability pins
  from the x86sim fork set for the multi-platform phase.

## 0.1.0

- First public release.
- `idev next` reports the setup state and the exact next command, with `--json`.
- `idev setup` installs the base toolchain and the optional React Native/Expo,
  Flutter, and KMP flows.
- `idev doctor` groups checks by class, prints `ok`/`WARN`/`FAIL`, and ends with
  the next command.
- `idev agents install|status|uninstall` manages the embedded skill for Claude
  Code and Codex.
- `idev update check` and `idev update apply` use GitHub Releases. `apply --all`
  updates every component, reconciles the manager artifact, and refreshes an
  installed agent skill.
- `idev update clean` shows update downloads and build caches, asks before
  removing them, and keeps the SDK, auth, config, state, xips, and payloads.
- `idev xcode` and `idev sdk` manage `Xcode.xip` and the private Darwin SDK.
- `idev devices`, `idev install-app`, `idev launch-app`, and
  `idev uninstall-app` cover the device loop.
- `idev ipad-screen` mirrors and controls a USB iPad over Tailscale. Tailscale
  is optional; `doctor` checks it only when the viewer is installed.
- `idev lsp` starts SourceKit-LSP in the LSP workspace root without the
  duplicate-toolchain `DEVELOPER_DIR`, fixing editor timeouts in monorepos.
- Pins: apple-dev `d0f4980`, xtool `7cc56c3`, pymobiledevice3 `11.58.0`.
