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
Mach-O. `--simulator` builds the iOS simulator layout and stops build-only;
installing or running it needs macOS and is out of scope. `--xcarchive` writes
`Products/Applications`, `dSYMs` and the root `Info.plist`. `--upload` signs
with the App Store identity and uploads; it needs `ASC_KEY_ID`, `ASC_ISSUER_ID`
and `ASC_KEY_PATH`, and the App Store record must exist for the bundle ID.
`--xcode-version`/`--xcode-build` set `DTXcode` when the SDK came from a `.xip`.

`idev ship` is the xtool SwiftUI path. React Native projects route through the
RN arm for `--xcarchive` and `--simulator`; Expo projects are refused and use
`idev expo`.

```bash
idev rn build-ios --xcarchive [PATH]
idev rn build-ios --simulator
```

## Xcode archive

```bash
idev xcarchive build/App.app --dsym build/dSYMs -o dist/App.xcarchive
idev xcarchive -workspace App.xcworkspace -scheme App -archivePath dist/App.xcarchive
```

With an app it packages the xtool/RN build output as a standard `.xcarchive`.
With `-project`, `-workspace`, `-archivePath` or a project in the current
directory it builds through the generic Xcode arm. It runs offline on the
private Python. `--creation-date` or `SOURCE_DATE_EPOCH` makes it reproducible.
Export with `idev xcodebuild -exportArchive`.

## macOS

`idev ship-mac [--notarize]` builds and signs a macOS `.app` from the current
SwiftPM package on Linux; notarization needs a Developer ID identity and the
same App Store Connect API values as `--upload`. This is a Linux build feature;
the macOS runtime and simulator are out of scope.

## Flutter

```bash
idev flutter ship
```

The Flutter ship path uses the private toolchain and the same Apple account
variables as `idev ship`.

## App Store Connect helper

```bash
idev asc stamp <app> <build>
idev asc stamp-sdk <app>
idev asc frameworks <app>
idev asc identity <app> <outdir>
idev asc given-identity <app> <outdir>
idev asc test-identity <app> <outdir>
idev asc validate <ipa>
idev asc upload <ipa>
idev asc publish <ipa|app> <notes.json>
```

`stamp` writes the build-environment keys App Store processing reads;
`stamp-sdk` fixes the SDK keys; `frameworks` validates embedded frameworks.
`identity`/`given-identity`/`test-identity` export a signed app: `identity`
uses the API key, `given-identity` uses `ASC_SIGNING_KEY`, `ASC_SIGNING_CERT`
and `ASC_PROFILE` with no API key, and `test-identity` checks without
publishing. `validate` checks offline, `upload` sends the build, and `publish`
performs the post-upload release steps (review submission stays manual).

`idev asc` and `idev provision-dev` run through the private pymobiledevice3
venv, so `cryptography` is available. `idev auth status`/`idev ship` use the
xtool account.

## Development profile and signing

```bash
idev provision-dev --bundle-id com.example.app --udid <udid>
idev provision-dev --bundle-id com.example.app --bundle-id com.example.widget --expect-group group.com.example
idev sign-dev /path/App.app
```

`provision-dev` creates a development profile (repeat `--bundle-id`/`--udid` for
more), with `--name`, `--out` and `--expect-group` options. `sign-dev` signs an
app with a development identity; optional arguments are the team and dev
directory. xtool remains the production signer.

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
