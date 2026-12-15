# Kotlin Multiplatform

```bash
idev setup --flow kmp
idev kmp /path/to/gradle/root
idev kmp . --module :shared --dynamic --xcframework
idev kmp . --target ios_simulator_arm64
idev kmp build-app --device /path/to/iosApp
idev build --project /path/to/iosApp
```

`idev kmp` links the iOS framework from the klibs Gradle builds on Linux.
Options:

| Option | Meaning |
|---|---|
| `--module :path` | One Gradle module. Default: every framework project. |
| `--target ios_arm64` | Device slice. Default. |
| `--target ios_simulator_arm64` | Simulator slice. |
| `--out DIR` | Output. Default: `<module>/build/omarchy-kmp/<target>`. |
| `--dynamic` | Link a dynamic framework. |
| `--xcframework` | Wrap the result as an xcframework. |

`idev kmp build-app [--simulator | --device [TEAMID]] [app]` reads
`KMP_GRADLE_ROOT`, `KMP_MODULE` and `KMP_FRAMEWORK` from the app's `xtool.env`,
links the framework when a Gradle source or Compose resource is newer
(`KMP_FORCE=1` always links), copies the xcframework to `Frameworks/`, ships the
app through `apple-tools/ship.sh`, and copies the Compose resources into
`compose-resources/` at the root of the `.app`. `--simulator` is the default;
it installs only into a booted simulator, and with none it keeps the `.app` and
reports the row as build-only (ship exits 3).

An xtool app with `KMP_GRADLE_ROOT` in `xtool.env` routes here from
`idev build` as `idev kmp build-app --device`; it never falls through to
`idev swift build`.

The Gradle init script uses `<target>AggregateResources` and
`kotlin-multiplatform-resources/aggregated-resources/<target>` so Compose
resources of dependency modules are bundled; it falls back to the project's
`assemble<Target>MainResources` when the aggregate task is absent.

The first run downloads the Kotlin/Native iOS runtime from Maven Central (about
300 MB) and, on x86_64, LLVM and libffi for the host (about 580 MB extracted).
Gradle downloads the Linux Kotlin/Native distribution into `KONAN_DATA_DIR`.
Both stay in `$IDEV_HOME/cache/kmp` and are fetched with the private Python. The
x86_64 archives are checked against SHA-256 pins in the script; `KMP_X64_SUMS`
can point at a SHA256SUMS file you trust for another Kotlin/Native version. An
archive with no digest is not fetched.

After linking, declare the framework as a binary target in the converted xtool
package and build the Swift app normally. The framework is signed with the app
by `idev sign-dev`/xtool.

## Rules

- A JDK on `PATH` and the project's Gradle wrapper are the only external
  prerequisites. idev installs neither; `idev doctor` reports the JDK it finds
  or the missing prerequisite. For a build with Android targets, point the
  Android SDK `sdk.dir` at the SDK.
- Do not skip the cache; do not delete another agent's cache mid-link.
- `idev kmp` is a passthrough for unusual flags; use `idev help kmp`.
