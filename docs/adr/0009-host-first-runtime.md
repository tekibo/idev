# 9. Host-first runtime with a private fallback

## Context

`idev` began as a private-always runtime: setup downloaded git, Python, Node,
Ruby, Rust, .NET, OpenSSL, libimobiledevice and helpers even when the host
already had a usable copy. That preserved the clean-host promise but duplicated
working host tools. The user requires the host to be preferred when it is
adequate, with the private tree as the fallback and `--private` as the force
isolation switch.

## Decision

`idev` probes host tools before it installs a component. The eligible set is
git, python3, node, ruby, rustc/cargo, dotnet, java, clang, openssl, make, zip,
rsync, jq, file, ideviceinfo, usbmuxd, and external flutter/godot/unity. Swift
is the pinned private cross-compiler and is not host-selected in this phase.
Each probe records path, version and a minimum/compatible gate.

The selected provider is written to `$IDEV_HOME/config/providers.json` and
reported by `idev doctor` as `provider.<component>` (`host` or `private`).
`host.<tool>` checks always show the host path and version. A private component
is not reported missing when an adequate host tool is in use.

`idev setup` skips the private download for a host-selected component. Link
farms keep stable private paths (`$IDEV_HOME/node/bin`, `python/bin`,
`cocoapods/ruby/bin`, `rust/cargo/bin`, `dotnet/sdk`) so payloads do not need a
second path model. The host binary is used; the module/gem/venv trees remain
private. Host use is read-only: idev never runs a package manager, never adds a
rustup target or .NET workload, and never writes outside `$IDEV_HOME`.

`idev setup --private` and the global `idev --private` force `PrivateState` for
every component. The private installers and release artifacts remain in the
release; a host-absent or below-minimum host falls back to them.

`idev lsp` runs the pinned private `$IDEV_HOME/bin/sourcekit-lsp` that matches
the private Swift toolchain. The initialize/workspace-root replay protocol is
unchanged.

## Consequences

- Doctor gains host checks and provider checks; private checks become
  provider-aware.
- Setup becomes a probe-then-install plan, not a fixed download list.
- The release still ships every private fallback.
- Auth/pairing state and the protected RN arm are untouched.
- A host with no adequate tools behaves exactly as the old private-always plan.
