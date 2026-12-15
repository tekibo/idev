# Expo and React Native

## Expo

```bash
idev expo run:ios
idev expo run:ios --configuration Release --device generic --output ./build
idev expo start
idev expo prebuild
idev expo export
idev ios                 # shorthand for expo run:ios
idev start               # shorthand for expo start
```

`run:ios` builds, installs, and launches. Options: `--configuration`,
`--device` (name, UDID, or `generic` for build-only), `--output`, `--binary`
(install an existing `.app`/`.ipa`), `--no-bundler`, `--no-build-cache`,
`--no-install`, `--scheme`, `--port`.

`start` runs Metro with the idev adapter: `--go`, `--dev-client`, `--host`,
`--port`, `--scheme`, `--clear`, `--tunnel`, `--offline`, `--no-dev`, `--minify`.
`prebuild` takes `--no-install`, `--no-clean`, `--npm`/`--yarn`/`--pnpm`/`--bun`,
and `--platform`. `export` takes `--output-dir`, `--platform`, `--clear`,
`--no-minify`.

The Expo CLI is the project's own local CLI, not a global install.

## Bare React Native

```bash
idev rn run-ios
idev rn build-ios
idev rn start
idev rn log-ios
```

`run-ios` accepts `--mode Debug|Release`, `--scheme`, `--device`, `--udid`,
`--binary-path`, `--no-packager`, `--port`, `--buildFolder`, `--only-pods`,
`--force-pods`. `build-ios` accepts `--mode`, `--scheme`, `--device`,
`--buildFolder`, `--only-pods`, `--force-pods`, `--simulator`, and
`--xcarchive [PATH]` (default `ios/build/<App>.xcarchive`). `start` takes
`--port` and `--reset-cache`.

## Passthroughs and environment

`idev expo ...` and `idev rn ...` run the project CLI with
`$IDEV_HOME/node/bin/node`; a missing private Node fails with that path. The
manager sets:

- `IDEV_HOME`
- `IDEV_NODE`
- `IDEV_APPLE_TOOLS`
- `IDEV_SWIFT_BIN`
- `DARWIN_SDK_BUNDLE`
- `PATH` with the private tools and project CLIs

Use `idev help expo` and `idev help rn` for the current flags.

## CocoaPods

```bash
idev pod install
idev pod update
```

The project's CocoaPods runs on portable Ruby with the private pinned gem tree,
the Linux hooks and shims, one Node preload, and the Expo autolinking patch. The
patch uses the private `$IDEV_HOME/python/bin/python3`; a missing interpreter
stops `pod` with that path. No system Ruby, gem, Bundler or `python3` is used.

## Rules

- Keep the project an ordinary Expo/React Native app. No per-project dev
  dependency, no `postinstall`, no patched `node_modules`.
- `idev setup --flow reactnative` installs the arm. `--no-expo` keeps bare RN.
- The RN arm is protected: never route these projects through the generic
  `xcodebuild`, `xcbuild` or sweetpad path.
- After a native dependency or config-plugin change, rebuild; Fast Refresh only
  covers JavaScript.
- `idev devices` before a device run; `idev launch-app --bundle-id <id>` for an
  app that is already installed.
