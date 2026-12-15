# Low-level tools

These commands wrap the shared apple-tools payload, the private xtool, or an
experimental script set. Use them when an arm's command does not expose what
you need, not as a first choice.

## xtool and the SDK

```bash
idev xtool <args...>           # any xtool command with the private environment
idev xtool-mp <args...>        # the multi-platform xtool (tvOS, watchOS, visionOS)
idev ds <args...>              # xtool ds
idev sdk status --json
idev sdk build /path/Xcode.xip /tmp/darwin-sdk --install
idev sdk install /path/Xcode.xip
```

`idev xtool` uses the base xtool; it selects the multi-platform one
automatically for a non-iOS `--triple`. `idev xtool-mp` forces it and needs
`idev setup --multi-platform`.

`idev sdk status --json` is the parsed SDK status. `idev sdk build` rebuilds
from a user-supplied Xcode with the pinned multi-platform archives and asserts
the SDK stamp. `idev sdk install` is the xtool passthrough used by the setup
docs; run `idev help sdk` for the documented subcommands.

## SwiftPM host manifests

```bash
idev host-manifests /path/to/package
idev host-manifests /path/to/package --self-test
```

Answers SwiftPM host manifest checks as if on a Mac, including transitive
dependencies, so packages whose manifest runs host-only checks still resolve.
`--self-test` runs the built-in checks.

## simview and machoload

```bash
idev simview build
idev simview test
idev simview test-m3      # also test-m4, test-m5, test-m6, test-m7
idev machoload [workdir]
```

`simview` runs the simview scripts from the apple-tools payload; the `test-m*`
variants select a device generation. `machoload` builds the Mach-O loader
experiment in the given working directory.

## sdk-free (experimental)

A no-Xcode path that builds a sysroot from an iOS device or an IPSW. The
sysroot lives under `$IDEV_HOME/sdk-free`.

```bash
idev sdk-free setup [--ipsw] [--repair]
idev sdk-free flutter-build --debug /path/to/app
idev sdk-free ship /path/to/app
idev sdk-free cc <args...>
idev sdk-free swiftc <args...>
idev sdk-free swift-build-stdlib <args...>
idev sdk-free swift-overlays <args...>
idev sdk-free swiftui-build <args...>
```

`--ipsw` takes the cache from an iOS update instead of a device; `--repair`
fixes an existing sysroot. This is experimental: prefer the normal arms, and
report the exact failure when it does not work.

## Tomacco frontend

```bash
idev tomacco status
idev tomacco enable /path/to/tomacco
idev tomacco disable
idev tomacco launch
```

Tomacco is installed separately by the user. idev only registers it (and adds a
desktop entry); it never downloads it and never signs in. Enable it only when
the user points at an evaluated install.

## Crash symbolication

```bash
idev ips-symbolicate Report.ips --binary Payload/App.app/App
idev ips-symbolicate Report.ips --binary App --binary Frameworks/Kit.framework/Kit
```

Reads the modern JSON `.ips` form only. A frame resolves against a `--binary`
whose `LC_UUID` matches the image, so pass the app executable and each
framework. It resolves function symbols only: no dSYM, DWARF, source names or
line numbers.
