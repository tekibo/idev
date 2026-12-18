# Probe: rewriting omarchy-apple-dev in Go

Status: probe only. Branch `rewrite/omarchy-go`, based on
`integration/self-contained-1.0` (`9a59b0e`). No implementation yet.

Question: can upstream be rewritten in pure Go, self-contained under
`$IDEV_HOME`, with Python eliminated — not forwarded, actually implemented?

## Inventory (upstream tree at `7ca1530`, 876 files)

| Kind | Files | Lines |
|---|---|---|
| Shell (`*.sh`) | 86 | 11,596 |
| Python (`*.py`) | 134 | 34,682 (76 non-test files: 24,824) |
| Python, extensionless | 3 | `linux-bin/xcodebuild` 2,124, `linux-bin/xcrun` 93, `cocoapods/shims/plutil` |
| Swift | 32 | 3,041 (incl. simview; `tools/darwin-tools` actool ≈1,400) |
| JavaScript | — | 80 (`cocoapods/node-linux.js` preload) |
| Ruby | — | 103 (`cocoapods/linux.rb` + shims; the gems themselves are external) |

Biggest Python files: `tools/ibmac.py` 4,373, `tools/xcodeproj2xtool.py` 3,502,
`tools/appintentsmeta.py` 1,748, `tools/xcbuild.py` 1,645, `tools/asc.py` 1,596,
`linux-bin/xcodebuild` 2,124 (extensionless). Python is also embedded in shell:
223 `python3` mentions across `*.sh`, ≈20 files with heredocs or inline `-c`
(plist edits in `install-toolchain.sh`, `ship.sh`, `flutter/build.sh`, …).

Imports are almost entirely stdlib (`sys`, `pathlib`, `os`, `subprocess`,
`plistlib` 41 sites, `json`, `struct`, `re`, `shutil`, `hashlib`, `argparse`,
`zipfile`, `xml`). Third-party exceptions: `cryptography` (10 files, really
`tools/asc.py`) and `pymobiledevice3` (below).

## Packages upstream takes

- **pacman (stage 1):** `usbmuxd zip base-devel git libimobiledevice openssl
  poppler libheif`.
- **AUR (stage 2):** `swift-bin`, plus `python312` around the `openssl-3`
  dependency rename.
- **Downloads:** xtool source (pinned commit), rcodesign 0.29.0, ipsw 3.1.743,
  OpenAppleMacros source (pinned commit), sweetpad CLI, Homebrew portable Ruby
  + CocoaPods gems (`gems.lock`), Swift tarball (via mise), rustup/dotnet/
  Flutter are external prerequisites, as are Node (project CLIs) and a JDK for
  KMP. `docs/DISTROS.md` lists the apt/dnf equivalents (build-essential,
  libimobiledevice-dev, poppler-utils, libheif-examples, python3-venv, llvm…).
- **Most-invoked external commands in sh+py:** `swift` 928, `python3` 298,
  `git` 147, `node` 109, `clang` 106, `swiftc` 100, `tar` 91, `pod` 61,
  `dotnet` 44, `zip` 35, `curl` 25, `openssl` 20, `ruby` 16, `cargo` 28,
  `usbmuxd` 6 — plus `pdftocairo`, `heif-convert`, `llvm-*`, `lipo`, `codesign`.

## Can Python be eliminated?

Per category:

1. **Stdlib scripts (≈25k lines) — yes, mechanical.** Go equivalents exist
   for everything except `plistlib`: a small plist reader/writer (XML +
   binary, the subset these scripts use) is a prerequisite package.
   Mach-O parsing (`struct`) maps to `debug/macho` plus custom loads.
2. **Python embedded in shell — yes.** It disappears when the shell does;
   those inline plist/JSON edits become Go functions.
3. **`cryptography` (`tools/asc.py`: App Store Connect JWT, certificate and
   PKCS#7 signing) — yes, with work.** Go stdlib covers ES256 JWT and x509;
   PKCS#7/CMS signed-data must be implemented (subset).
4. **`pymobiledevice3` — the blocker.** It is not a script; it is the device
   stack: `tools/tailnet-tunnel.py` imports its RemotePairing tunnel
   (QUIC, or TLS-PSK on Python 3.13+), pair-record generation and
   `start_tunnel_over_remotepairing`; `tools/ipad-screen.py` runs its CLI
   in-process; `device-run.sh` shells out for lockdown/install/launch/DDI.
   Pure Go means reimplementing usbmuxd (easy), lockdown pairing + TLS with
   client certs (medium), install/launch plist services (medium), and the
   RemotePairing tunnel (hard). Separately, Swift's `lldb` links
   `libpython3.x`, so a `libpython3.12.so` must ship contained even if no
   interpreter is ever invoked.
5. **Not Python, but also not Go:** `pod` is a Ruby gem (portable Ruby stays),
   shell/Expo CLIs are Node programs (Node stays), `actool` is Swift
   (`tools/darwin-tools`, keep the built artifact or rewrite separately).

## Verdict

Pure Go with **zero Python interpreter** is achievable for all build,
packaging, signing and routing logic. The single hard decision is the
device stack: reimplement `pymobiledevice3` in Go (large, protocol-risky),
or isolate it as the one remaining private venv used only for device
services. Either way it stays self-contained under `$IDEV_HOME`.

Suggested order if pursued: plist + Mach-O helper packages → build-project
router/detect → `xcbuild`/`xcodebuild` stand-ins → ship/device-run → asc and
signing crypto → the three big parsers (`ibmac`, `xcodeproj2xtool`,
`appintentsmeta`) last → device-stack decision.
