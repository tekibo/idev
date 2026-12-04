# .NET for iOS apps, built on Linux

Microsoft builds .NET for iOS apps on a Mac only: the iOS workload does not
install on Linux, and on Windows it hands the build to a "Mac build host".
Nothing in the build really needs macOS. The workload's MSBuild tasks are
managed code, the iOS runtime packs are files, and the native steps are Xcode's
tools, which the Darwin SDK already has on Linux.

`idev` owns the arm:

```
idev setup --flow dotnet      # payload + SDK + workload + hook
idev dotnet setup             # the same component without the payload step
cd MyApp                      # dotnet new ios, or an existing net*-ios project
idev dotnet build --simulator # -> bin/Debug/net10.0-ios/iossimulator-arm64/MyApp.app
idev dotnet build --device -c Release  # ios-arm64, unsigned
idev dotnet doctor --json     # SDK, workload, hook, and Xcode stand-in
```

The SDK, iOS workload, startup hook, and Xcode.app stand-in live in
`$IDEV_HOME/dotnet`; the release payload is `$IDEV_HOME/dotnet/payload`. NuGet
packages go to `$IDEV_HOME/cache/nuget`, and the CLI home is
`$IDEV_HOME/dotnet/home`; no system .NET SDK is used.

## Pins

`sources.lock` pins the exact SDK (`10.0.404`) tarball per architecture by URL
and SHA-256. The default iOS workload manifest (`27.2.10000`, matching iOS
27.2) is pinned by URL, SHA-256, and NuGet's SHA-512. A Darwin SDK of another
version resolves the newest stable manifest from NuGet and verifies the SHA-512
NuGet publishes; `IOS_MANIFEST_VERSION` can select a specific version.

## What needed a Mac, and what stands in for it

| Mac part | Where it bites | On Linux |
| --- | --- | --- |
| Workload host list | `dotnet workload install ios`: the mono toolchain manifests list only `win-*`/`osx-*` | `setup` adds `linux-x64`/`linux-arm64` to its own SDK's manifests, then installs the workload manifest matching the Darwin SDK |
| `/usr/lib/libc.dylib`, `/usr/lib/libSystem.dylib` | The tasks P/Invoke them by path | A startup hook (`hook/`) resolves both to `hook/macshim.c` |
| Xcode.app | The tasks validate an Xcode bundle and read the SDK | A directory with the SDK version plists, a refusing `MacOS/Xcode`, and links to the Darwin SDK |
| `xcrun` | actool, ibtool, clang, install_name_tool, simctl, codesign | `bin/xcrun`: the SDK's tools, the private Swift clang with an Apple target, apple-tools' sdk-free shims, and the private Python |
| `derq` | A simulator executable embeds entitlements in DER | `bin/derq.py` |
| `codesign` | Ad-hoc signing of the app and its dylibs | `bin/codesign` through the private rcodesign |
| Mono's AOT compiler | Every arm64 iOS target runs it | **NativeAOT** compiles the app instead (`PublishAot=true`, `_IsPublishing=true`) |
| `cc` for the hook's native part | `libmacshim.so` | The private Swift `clang`; no system compiler |

## Limits

- **NativeAOT only.** The interpreter, Hot Reload, and the Mono debugger are
  out; the app must be trimming- and AOT-compatible.
- **Device builds are unsigned.** Sign the `.app` with your identity and
  install it with xtool.
- iOS only. tvOS and Mac Catalyst use the same steps but are not wired here.
- Running a simulator app needs a configured simulator; building does not.

## Verification

Verified 2026-12-04 on x86_64 Linux with the Darwin SDK from Xcode 27.2:

- SDK `10.0.404` installed from the pinned tarball; `dotnet --version` and
  `dotnet workload list` show the private root and `ios 27.2.10000/10.0.100`.
- A `net10.0-ios` UIKit counter (`HelloCounter`) built cleanly for
  `iossimulator-arm64` (Debug) and `ios-arm64` (Release) through `idev dotnet
  build`; the device app is unsigned by design.
- Running either app is **build-only** here: no simulator or iPhone is
  configured on this host.

