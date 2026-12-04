# Coding standards

One Go module. One `idev` binary. The standards below are what `/code-review` checks against.

## Layers

```text
cmd → cli → manager → platform/tools
```

- `cmd/idev` contains no logic. It calls `cli.Run`.
- `internal/cli` parses flags and renders text. It calls `internal/manager`.
- `internal/cli/help` owns the command tree and focused help renderers.
- `internal/manager` is the application service layer. It composes operations, owns the command DTOs, and does not print.
- `internal/manager/*` owns one use case per package.
- `internal/platform/*` probes, executes, configures, persists, and handles release downloads.
- `internal/tools/*` owns external tool adapters and installers.

No package imports `cmd` or `internal/cli`.

## Rules

- Every Go file is 120 lines maximum. Split by responsibility.
- No exec outside `internal/platform/execx`.
- No hardcoded container paths, App IDs, or project names.
- No AUR helper, no package upgrade, no package replacement.
- No test file survives a boundary. The global gate is the proof.
- No stub artifact that exists only to be removed later.
- No fallback ladder or synthetic success path.
- `gofmt` is mandatory.
- Package comments are mandatory.
- New top-level directories update the layout rules and `scripts/check-layout`.

## Host-first contract

- Probe the host before installing a component. An adequate host tool is used
  and linked into the stable private path; the private component is the
  fallback.
- The selected provider is persisted and reported by `doctor`. A private check
  must not fail when an adequate host provider is in use.
- Host use is read-only: no package manager, no sudo, no rustup target or .NET
  workload mutation, and no writes outside `$IDEV_HOME`.
- `idev setup --private` / global `--private` forces the fully isolated plan.
- LSP follows the Swift provider without changing the initialize/root replay
  protocol.

## Self-contained contract

- `idev` never installs a system package and never runs `sudo`.
- Every runtime dependency lives under `$IDEV_HOME`.
- Installers write only under `$IDEV_HOME`; the only external paths are the auth and pairing state exposed by a symlink or bind mount.
- A missing `$IDEV_HOME` or missing auth target fails closed with the expected path. It never starts a fresh state.
- Auth state is read-only to automation: `xtool auth status` only; never login, logout, rotate, or rewrite the token.
- Every downloaded artifact is pinned by URL and SHA-256 in `sources.lock` or the release manifest.
- A component that cannot be installed without system packages is a design bug, not a fallback.

## Arms

- An arm owns its root, engine, environment and wrappers.
- The shared layer is `apple-tools`, `xtool`, `pymobiledevice3`, `rcodesign` and `ipsw`.
- The RN arm never uses the generic `xcodebuild`, `xcbuild` or sweetpad path.
- The xcode arm never mutates the SDK view the RN arm overlays.
- `idev build` routes by project kind. `idev xcodebuild` refuses RN and Expo projects.
- A new arm needs a payload, a release archive, a manifest entry, a CLI command, a doctor check, a verification row and its system-free install path.

## Releases

- User installs read idev releases only.
- Release downloads go through `internal/platform/release`.
- A manager self-update writes a temporary file and renames it over the target; it never truncates a running binary.
- The port target is frozen per release. A new upstream HEAD is the next release’s delta.
- No phase ships on upstream evidence alone; the verification matrix records what idev ran.

## Gate

```bash
go build ./...
go vet ./...
go test ./...
scripts/check-layout
scripts/check-imports
scripts/check-architecture
scripts/check-neovim
```

`scripts/check-architecture` enforces the line limit, forbidden paths, forbidden commands, import boundaries, App IDs, test-file absence, no-AUR policy, gofmt, and package comments.
