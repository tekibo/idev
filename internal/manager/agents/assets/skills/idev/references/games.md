# Godot and Unity

The game shell arm exports an iOS Xcode project and builds it with the generic
xcode arm. The editors stay separate from idev releases.

```bash
idev setup --flow games     # Godot editor/template + both export drivers
idev godot setup --dry-run
idev godot export --project . --preset "iOS"
idev godot build --release
idev godot doctor --json

idev unity doctor --json
idev unity export --device
idev unity build
idev unity setup           # refuses and prints the external prerequisite
```

`idev build` routes a `project.godot` to `idev godot build` and a
`ProjectSettings/ProjectVersion.txt` to `idev unity build`.

## Godot

`idev godot setup [--force] [--dry-run]` installs the pinned editor and iOS
export template. `export [--project DIR] [--out DIR] [--preset NAME]` writes
`DIR/build/godot-ios/<name>.xcodeproj`; `build` exports and then runs
`idev xcodebuild` (unsigned arm64), with `--release` for the Release
configuration. `doctor [--json]` reports the editor and template.

Godot 4.7.2's Linux editor is pinned by URL and SHA-256 in `sources.lock` (for
`x86_64` and `aarch64`) with the export template. The install lives under
`$IDEV_HOME/games/godot/4.7.2`; only `templates/ios.zip` survives extraction.
The editor writes the Xcode project headless. The project needs an iOS export
preset (`Project > Export > iOS`) with a bundle identifier, an app icon, and the
Compatibility renderer for a simulator run. The exported project builds for iOS
devices (unsigned); the 4.7.2 simulator slice is x86_64 only.

## Unity

Unity is external. Install the Linux editor with the Unity Hub or Unity's CLI
and add iOS Build Support, activate a license, then either set `UNITY_EDITOR`
or install at `~/Unity/Hub/Editor/<version>/Editor/Unity`. `UNITY_HOME` selects
the home the editor runs with when the license is not in `$HOME`.

`export [--project DIR] [--out DIR] [--device]` writes
`DIR/build/unity-ios/Unity-iPhone.xcodeproj` (simulator by default); `build`
exports and then runs `idev xcodebuild`; `doctor [--project DIR] [--json]`
reports the external editor and its iOS Build Support. idev runs Unity in
batchmode with `IdevBuild.cs`, then `fix-project.py` links the editor's Linux
IL2CPP, adds the `libtool` stand-in and switches the ABI check to `llvm-nm`.
idev never downloads, installs, or licenses Unity.
