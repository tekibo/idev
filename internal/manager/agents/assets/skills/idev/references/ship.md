# Ship and App Store Connect

## SwiftUI

```bash
idev ship --device
idev ship --device TEAMID
idev ship --simulator
idev ship --xcarchive [PATH]
idev ship --upload
TRIPLE=arm64-apple-tvos idev ship --device
```

`idev ship --device` builds a device build and stamps the real SDK into the
Mach-O. `--simulator` builds the device layout for the simulator and installs
it only into a booted simulator (local `xcrun`, or the `SIM_MAC` ssh target);
on plain Linux with no simulator it keeps the build and fails with the exact
reason, so record the row as build-only. `--xcarchive` writes `Products/Applications`, `dSYMs`
and the root `Info.plist`. `--upload` uploads after signing; the App Store
record must exist for the bundle ID before the first upload. `--device` and
`--simulator` cannot be combined with `--upload` or `--xcarchive`.

`idev ship` is the xtool SwiftUI path. React Native projects route through the
RN arm for `--xcarchive` and `--simulator`; Expo projects are refused and use
`idev expo`.

```bash
idev rn build-ios --xcarchive [PATH]
idev rn build-ios --simulator
idev ship --xcarchive [PATH]        # RN project: same path
```

`--xcarchive` packages the RN build's `.app` and `*.dSYM` through the private
Python. `--simulator` drives the RN engine's `iphonesimulator` destination; on
plain Linux a real simulator build is build-only and no launch is claimed.

## Xcode archive

```bash
idev xcarchive build/App.app --dsym build/dSYMs -o dist/App.xcarchive
```

Runs offline on the private Python. `--creation-date` or `SOURCE_DATE_EPOCH`
makes it reproducible.

## macOS

`idev ship-mac [--notarize]` builds and signs a macOS `.app` from the current
SwiftPM package; notarization needs the same API key variables as `--upload`.

## Remote simulator

`idev simctl-remote [app dir]` builds a simulator app and installs, launches
and screenshots it on a Mac over `SIM_MAC`; set `ARCHRUN` to the chroot
runner. It is separate from `idev ship --simulator`.

## Flutter

```bash
idev flutter ship
```

The Flutter ship path uses the private toolchain and the same Apple account
variables as `idev ship`.

## App Store Connect helper

```bash
idev asc stamp <app>
idev asc validate <app>
idev asc upload <app>
idev asc publish <app>
```

`stamp` writes the build-environment keys App Store processing reads.
`validate` checks offline. `upload` sends the build. `publish` performs the
post-upload release steps; it is opt-in and prints what it will do.

`idev asc` and `idev provision-dev` run through the private pymobiledevice3 venv,
so `cryptography` is available. `idev auth status`/`idev ship` use the xtool account.

## Development profile and signing

```bash
idev provision-dev --bundle-id com.example.app --udid <udid>
idev sign-dev /path/App.app
```

`provision-dev` creates a development profile. `sign-dev` signs an app with a
development identity. xtool remains the production signer.

## Credentials

- Never ask for a password, 2FA code, app-specific password, or API key in chat.
- The user stores App Store Connect API values in their own environment or
  `$IDEV_HOME` config, not in the repo.
- The signing identity, provisioning profile, and App Store Connect key are the
  user's. Do not copy them into logs, fixtures, or commits.

## Rules

- Do not submit for App Store review or release to users without explicit
  approval.
- TestFlight upload is fine when the user asks for a build.
- `idev ship --upload` is a network and account action; report the exact failure
  without echoing credentials.
- After a failed upload, check `idev asc validate` before retrying.
