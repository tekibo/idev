# Vendored source

The Kotlin Multiplatform scripts in this directory are vendored from the
pinned apple-dev commit in `internal/platform/config/sources.lock`.

- apple-dev commit: `7ca15300e5e27f6b60cf9b811f9899731edac7b2`
- `ios-kmp.init.gradle` reads `<target>AggregateResources` for the Compose
  resources of dependency modules, with `assemble<Target>MainResources` as the
  fallback.
- `build-app.sh` links the framework, ships the xtool app through
  `apple-tools/ship.sh`, and copies the Compose resources into the `.app`.

The scripts use `$IDEV_HOME/cache/kmp`, require `DARWIN_SDK_BUNDLE`, keep
Gradle's Kotlin/Native data under the same private cache, and download with the
private Python. The JDK and the project's Gradle wrapper are external
prerequisites.

Follow `docs/UPSTREAM.md` to port upstream changes. The user-facing surface
does not show the upstream names.
