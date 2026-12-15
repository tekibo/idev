# .NET for iOS

`idev` builds `net*-ios` projects on Linux with its own .NET SDK and the iOS
workload. No system .NET SDK is used after setup.

```bash
idev setup --flow dotnet      # payload + SDK + workload
idev dotnet setup             # component only, when the payload is installed
idev dotnet setup --force     # reinstall SDK, workload, hook and Xcode stand-in
idev dotnet doctor --json     # SDK, workload, hook, Xcode stand-in
idev dotnet build --simulator # iossimulator-arm64, ad-hoc signed
idev dotnet build --device -c Release  # ios-arm64, unsigned
```

`idev dotnet build [--simulator|--device] [-c Debug|Release] [project] [-- msbuild args...]`
defaults to the simulator. `idev build` detects a `.csproj` whose
`TargetFramework` or `TargetFrameworks` contains `net*-ios` and routes it here.

## Layout

- `$IDEV_HOME/dotnet/sdk`: private SDK (pinned `10.0.404` tarball).
- `$IDEV_HOME/dotnet/payload`: ported `dotnet/` scripts and hook.
- `$IDEV_HOME/dotnet/linuxhost`: startup hook and `libmacshim.so`.
- `$IDEV_HOME/dotnet/Xcode.app`: the stand-in the tasks validate.
- `$IDEV_HOME/cache/nuget`: NuGet packages.
- `$IDEV_HOME/bin/dotnet`: manager link.

## Pins and workload

The SDK tarball is pinned per architecture by URL and SHA-256. The default iOS
workload manifest (`27.2.10000`) matches iOS 27.2 and is pinned by URL,
SHA-256, and NuGet SHA-512. A different Darwin SDK version resolves the newest
stable manifest for that iOS version from NuGet and verifies the published
SHA-512; `IOS_MANIFEST_VERSION` selects a specific manifest.

## Build model

`build.sh` uses NativeAOT (`PublishAot=true`, `_IsPublishing=true`), not Mono
AOT. The MSBuild tasks run on Linux through the startup hook, the Xcode.app
stand-in, and `bin/xcrun`; the hook and the Apple clang target use the private
Swift clang. A device build is unsigned: sign the `.app` with your identity and
install it with xtool.

## Limits

Mono-only features (interpreter, Hot Reload, Mono debugger) are unavailable.
Running a simulator app needs a configured simulator; building does not.
