# `idev doctor`

`idev doctor` inspects the host floor, the private runtime, the auth state, the
arms, and the current project. It is read-only.

## Output

Text output groups checks by class and prints `ok`, `WARN`, or `FAIL`, followed
by the next command. `idev doctor --json` is the stable machine-readable form.

The top-level fields are:

| Field | Meaning |
|---|---|
| `version` | CLI version |
| `home` | `$IDEV_HOME` |
| `distro` | host distribution name |
| `host_floor` | `host`, `distro`, `ok`, and the host-floor `checks` (omitted with `--private`) |
| `checks` | every host, private, and project check |
| `summary` | counts by status |

Each check includes `id`, `class`, `status`, `fixable_by`, `detail`, `hint`,
`critical`, and `version` when the tool reports one. The legacy `manager` and
`system_plan` fields are gone: there is no package plan to report. The Node,
Python and pymobiledevice3 checks print the version reported by the private
runtime.

## What it checks

| Area | Examples |
|---|---|
| Host floor | Linux, architecture, glibc, `/bin/sh`, coreutils, USB access |
| Private runtime | Swift, Node (with its version), Python, Ruby, git, OpenSSL, libimobiledevice, usbmuxd |
| Auth state | xtool token, token hash, pairing records, `idev auth status` |
| Shared toolchain | xtool, pymobiledevice3, CocoaPods, rcodesign, ipsw |
| Apple tooling | Darwin SDK, `actool`, OAM |
| Arms | RN, xcode, xcode-tools, Flutter, KMP, dotnet, rust, shells |
| iPad viewer (optional) | userspace Tailscale, viewer script, device transport |
| Project | project kind, bundle ID, and build files |

The private Node check runs `$IDEV_HOME/node/bin/node --version` and reports that
version in text and JSON. A missing executable, or one that differs from the
lock pin, fails the check with the expected path.

`private.pod` runs the private wrapper and reports the installed Ruby and
CocoaPods versions next to the pin.

## Host floor

`idev system plan` reports the host floor:

- Linux `x86_64` or `aarch64`
- glibc
- `/bin/sh` and coreutils
- USB access for a connected device

It does not print a package command and it never runs `sudo`. A missing item is
a host problem, not an idev install step. `idev setup` stops before writing when
a floor item is missing.

## Auth gate

The doctor reads `idev auth status --json` and compares the account, team and
expiry with the recorded state. It warns before setup, update, repair or a
relocation would touch the token. A changed token hash, a missing state target
or a dangling auth link is a `FAIL` with the expected path.

The reusable gate is `/tmp/opencode/idev-auth-gate.sh` (transient, not
committed). It creates a fixture `HOME` and `IDEV_HOME` with a token and pairing
records, hashes both, runs setup, update, repair and a relocation against the
sandbox, and asserts the hashes and `idev auth status --json` account, team and
expiry are unchanged. It also covers missing-root, missing-state, stale-link and
read-only-login failures.

Run the same gate by hand against the real token before and after a release:

1. Record `idev auth status --json` and `sha256sum ~/.config/xtool/data/XTLAuthToken`
   plus the pymobiledevice3 `*.plist` hashes.
2. Run `idev setup --base`, `idev update check`, `idev auth migrate`, then move
   `$IDEV_HOME` and run `idev auth migrate` again.
3. Assert the status fields and every hash are unchanged and that no login
   prompt appears. Do not copy the real token into a sandbox or into a report.
4. Run `idev auth confirm` only after the comparison passes.

## Exit codes

`0` when no critical check is missing; `1` when a critical check fails. `WARN`
lines are advice.

## Next

`idev next` is the shorter setup view: it prints only the steps and the one
command to run next. A missing host-floor item shows as `idev system plan`, not
a package command. Use it before retrying a failed command.
