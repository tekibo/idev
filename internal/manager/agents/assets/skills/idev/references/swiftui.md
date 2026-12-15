# SwiftUI and xtool

## Create

```bash
idev new MyApp --bundle-id com.example.myapp
idev new MyApp --skip-setup
```

`--skip-setup` passes xtool's non-interactive setup flag. Without a bundle ID,
the project is created unset; set it before the first signed build.

## Inspect and change

```bash
idev project type
idev project info --json
idev project apps --json
idev project set-bundle-id --value com.example.myapp
idev project clean
```

The bundle ID lives in `xtool.yml` as the App ID slot. Do not create a new App ID
without the user's approval. The installed identifier may be
`XTL-<team>.<id>`; that is the signed installed value, not a new slot.

## Build and run

```bash
idev swift build
idev swift run
idev swift new MyApp
idev swift generate-xcode-project
idev swift build-server
```

`idev swift run` builds, installs, and launches through xtool and the private
device tooling. Run long builds in the background.

## Device run

```bash
idev device-run
idev device-run --lldb
idev device-run --attach
idev device-run --rsd HOST PORT App.ipa --console 30
idev device-run --rsd HOST PORT App.ipa --symbolicate ./crashes
idev ips-symbolicate ./crashes/Report.ips --binary Payload/App.app/App
```

The helper uses the apple-tools payload and the Darwin SDK. See
[devices](devices.md) for the tunnel and privilege rules.

## Ship

```bash
idev ship --device
idev ship --device TEAMID
idev ship --upload
```

`--device` builds for a device. `--upload` uploads after signing; the App Store
record must already exist for the bundle ID. See [ship](ship.md) for the full
option set and the App Store Connect steps.

## App icon

```bash
idev compile-app-icon /path/to/App.app
```

The compiler resolves the SDK from `DARWIN_SDK_BUNDLE` and uses `actool`. The
Icon Composer `automatic-gradient` background fill is supported by the pinned
AssetKit revision.

## Xcode project conversion

```bash
idev xcodeproj2xtool /path/to/App.xcodeproj --out omarchy-xtool
idev xcodeproj2xtool --self-test
```

Options: `--target NAME` for a multi-target project, `--configuration NAME`,
and `--bundle-id ID` (sets the app ID and rebases extension IDs). The converter
preserves Swift package pins, exact versions, revisions, and branch
requirements. A branch pin warns when `Package.resolved` holds a commit the
build does not follow.

## Rules

- xtool is the only signer and provisioner. Never add ad-hoc signing.
- Keep the project an ordinary xtool/SwiftUI app: no per-project dev dependency,
  no `postinstall`, no patched `node_modules`, no project shim.
- Use `idev next` after a failure before retrying.
