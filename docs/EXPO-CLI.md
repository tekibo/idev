# Expo CLI compatibility and upgrade playbook

Read this when an Expo SDK upgrade or downgrade breaks the iOS build. It describes the manager hook, the fragile seams, and the native environment contract.

## Ownership

The RN arm is idev-owned. It is installed at `$IDEV_HOME/react-native`; the engine binary is `$IDEV_HOME/bin/expo-build-bin`. The arm owns Xcode project semantics and emits PIF for Swift Build. It never signs; `xtool` is the only signer. It never syncs from upstream.

## Version model

The project `expo` package pins a compatible `@expo/cli`. The lockfile pins the exact version. The CLI is bundled at:

```text
node_modules/expo/node_modules/@expo/cli
```

and may be hoisted at:

```text
node_modules/@expo/cli
```

`idev expo` always runs the project local `node_modules/.bin/expo`. It never runs `npx expo`.

Known baseline:

| Expo SDK | `expo` | `@expo/cli` | Status |
|---|---|---:|---|
| 58 | 58.0.23 | 58.1.19 | current baseline: Release, Debug, dev client, native modules |
| 57 | not validated | not validated | older adapter path; no current test |
| 56 | not validated | not validated | older install path; no current test |

## Native environment contract

The manager sets every path. No script defaults to a container path. In the self-contained runtime, Node and Python come from `$IDEV_HOME`, not the host.

| Variable | Meaning |
|---|---|
| `IDEV_HOME` | private root |
| `IDEV_BIN` | manager binary |
| `DEVELOPER_DIR` | private Darwin SDK `Developer` directory |
| `IDEV_SWIFT_BIN` | private Swift binary directory |
| `IDEV_APPLE_TOOLS` | private Apple tooling checkout |
| `IDEV_BUILD_ONLY` | `1` during a build that must not install and must not launch |
| `ENGINE` | `$IDEV_HOME/react-native/bin/build` |
| `EXPO_BUILD_BIN` | `$IDEV_HOME/bin/expo-build-bin` |
| `SWBBUILDSERVICE_PATH` | `$IDEV_HOME/bin/SWBBuildService` |
| `SWIFT_BUILD_PATH` | private Swift Build checkout |
| `IDEV_NODE` | `$IDEV_HOME/node/bin/node`; the Expo wrapper and RN command run the project CLI with it |
| `NODE_OPTIONS` | `--require $IDEV_HOME/react-native/tools/node-darwin.js` |
| `PATH` | private Node bin, private Swift bin, Expo bin, RN bin, Apple tools, private bin, Darwin SDK bin, bundled Python, system PATH |
| `LD_LIBRARY_PATH` | private Swift runtime, private compat libraries, system libraries |

The private `pod` wrapper sets `GEM_HOME`, `GEM_PATH`, `LANG`, `LC_ALL`, `COCOAPODS_DISABLE_STATS`, and `CP_HOME_DIR=$IDEV_HOME/cache/cocoapods`. It runs `patch-expo-autolinking.py` before `pod install` so Expo precompiled-module extraction uses the bundled `bsdtar` or the `--wildcards` fix. It runs the portable Ruby from the shared CocoaPods layer. The Expo CLI resolver uses the project's `node_modules/.bin/expo`.

## What the manager hooks

| Seam | Current code | Stability | Action on missing seam |
|---|---|---|---|
| `process.platform` | getter returns `darwin` | high | fail with CLI version |
| `configureCodeSigning` | no-op `ensureDeviceIsCodeSignedForDeploymentAsync` | medium | fail with CLI version |
| `installOnDeviceAsync` | `IDEV_BIN install-app` when `IDEV_BIN` is set; `IDEV_BUILD_ONLY=1` returns without installing and without launching | medium | fail loudly; no `devicectl.js` fallback |
| `expo-modules-macros` | Linux scanner for one call | medium | fail with CLI version |
| `xcodebuild` arguments | known flag set plus `KEY=VALUE` overrides | medium | fail with unknown flag |
| Project model | `dump-pif`, `stage-xcframeworks`, Pods, xcconfigs | independent | update for SDK and RN changes |
| Dev-client launch | `--initialUrl` through `idev install-app` | medium | fail with the expected argument |
| Metro preflight | `expo start`, `run:ios`, `run:android` | high | update command list |

### Fragile assumptions to verify first

1. Module request substrings: `configureCodeSigning`, `installOnDeviceAsync`, `expo-modules-macros`.
2. Export names: `ensureDeviceIsCodeSignedForDeploymentAsync`, `installOnDeviceAsync`, `scanModules`.
3. The old `start/platforms/ios/devicectl.js` path must not exist in the native flow.
4. `xcodebuild` stdout lines `export CONFIGURATION_BUILD_DIR=` and `export UNLOCALIZED_RESOURCES_FOLDER_PATH=`.
5. The `xcodebuild` flag set and ignored `KEY=VALUE` overrides.
6. The dev-client `--initialUrl` argument.
7. The project binary path `node_modules/.bin/expo`.

If a hook target is missing, fail with the CLI version and the expected seam. Silent fallback is a bug.

## SDK 58 notes

- CLI 58.1.19 is the proven baseline.
- The manager install path calls `idev install-app` directly.
- Precompiled Expo modules use `EXPO_USE_PRECOMPILED_MODULES=1` and `EXPO_PRECOMPILED_FLAVOR=debug|release`. Clean `ios/Pods` and `ios/build` when switching flavors.
- Dev client and Metro work. The launcher discovery filter can hide the `XTL-` server. Use `IDEV_DEV_SERVER_URL` and `--initialUrl`.

## Auth state

The Expo flow does not own Apple auth. It uses the xtool token and pairing records through `idev auth`, `idev install-app` and `idev launch-app`. The self-contained migration moves the auth directories with a copy → verify → swap → verify → rollback sequence and keeps the hardcoded path through a symlink or bind mount. The Expo flow never runs `xtool auth` login or logout.

## Self-contained runtime

Node, Python, Ruby and the helper binaries come from `$IDEV_HOME`. The Expo arm must not call a host `node`, `npm`, `python3` or `pod`. The private Node comes from the official nodejs.org distribution, pinned per architecture and checked against the official `SHASUMS256.txt`. `idev expo` and `idev rn` select `$IDEV_HOME/node/bin/node` explicitly, and the private bin is first on `PATH` so Metro and npm scripts cannot silently pick up a host Node. A missing runtime fails closed with the expected `$IDEV_HOME` path. The root is relocatable: after a move, `idev repair` rewrites the wrappers and `idev doctor` verifies the Expo environment.

## Upgrade and downgrade checklist

1. Record `expo` and `@expo/cli` versions.
2. Run `idev doctor` before and after.
3. Install dependencies. Do not use `npx expo`.
4. Run `idev expo prebuild --clean` when the native layout changed.
5. Build Release: `idev expo run:ios --configuration Release --device <udid>`.
6. Build Debug: `idev expo run:ios --device <udid>`.
7. Verify the hook loaded, the install path used, the product path, the launch PID, the Metro bundle request, and the native module render.
8. If a hook is missing, inspect the CLI module layout and exports, update the adapter, and add the version to the matrix. Do not patch `node_modules`.
9. Commit the adapter and the version note together.

## Adapter design

```text
adapter = detect(project)       // sdk56 | sdk57 | sdk58
adapter.applyPlatformGate()
adapter.disableSigning()
adapter.installAndLaunch(props) // direct idev install-app
adapter.wrapScanner()
adapter.xcodebuildContract()
```

The adapter resolves the CLI dynamically, verifies exports before wrapping, logs the adapter and seams, fails with a clear unsupported-version message, and prefers external command seams over private JS modules.

## Contract checks

Minimum matrix per supported SDK:

- managed app, no dev client, Debug, source pods
- managed app, no dev client, Release, release pods
- dev client, Debug, Metro
- precompiled modules, debug flavor and release flavor
- build-only CI for every SDK
- device install and launch for the current SDK

Each check asserts platform gate, signing no-op, install path, product path, launch, Metro bundle request. Temporary tests are deleted after the boundary.

## Do not

- Do not use `npx expo` for iOS builds.
- Do not patch `@expo/cli` and `node_modules`.
- Do not add a per-project dev dependency.
- Do not ignore a missing hook.
- Do not create a new bundle identifier to make install work.
- Do not route RN or Expo through the generic `xcodebuild`, `xcbuild` or sweetpad path.
