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
and `critical`. The legacy `manager` and `system_plan` fields are gone: there is
no package plan to report.

## What it checks

| Area | Examples |
|---|---|
| Host floor | Linux, architecture, glibc, `/bin/sh`, coreutils, USB access |
| Private runtime | Swift, Python, Node, Ruby, git, OpenSSL, libimobiledevice, usbmuxd, prebuilt helpers |
| Auth state | xtool token, token hash, pairing records, `idev auth status` |
| Shared toolchain | xtool, pymobiledevice3, CocoaPods, rcodesign, ipsw |
| Native runtime | `private.runtime`, `private.git`, `private.openssl`, `private.libimobiledevice`, `private.usbmuxd`, `private.helpers` |
| Device transport | `private.usbmuxd_socket`: host socket, private socket, or a WARN that no daemon is running |
| Apple tooling | Darwin SDK, `actool`, OAM |
| Arms | RN, xcode, xcode-tools, Flutter, KMP, dotnet, rust, shells |
| iPad viewer (optional) | userspace Tailscale, viewer script, device transport |
| Project | project kind, bundle ID, and build files |

## Host floor

`idev system plan` reports the host floor:

- Linux `x86_64` or `aarch64`
- glibc
- `/bin/sh` and coreutils
- USB access for a connected device

It does not print a package command and it never runs `sudo`. A missing item is
a host problem, not an idev install step. `idev setup` stops before writing when
a floor item is missing.

## Native runtime

The doctor probes each private runtime wrapper with the runtime environment:

- `private.git` runs `git --version`
- `private.openssl` runs `openssl version`
- `private.libimobiledevice` runs `ideviceinfo --version`
- `private.usbmuxd` runs `usbmuxd --help`
- `private.helpers` probes `zip`, `rsync`, `make`, `file` and `jq`

All five are critical. A missing runtime reports the expected
`$IDEV_HOME/runtime` path and the `idev setup --runtime` command. `private.xtool`
runs `xtool --version` and fails when the output does not contain the
`sources.lock` pin.

`private.usbmuxd_socket` is a WARN when neither `/var/run/usbmuxd` nor a private
socket exists. The private `usbmuxd` binary is installed but not started:
`idev devices` prefers the host daemon and fails closed with the socket path
instead of starting a second daemon. Run `idev runtime usbmuxd` in another
terminal when the host has no daemon.

## Auth gate

The doctor reads `idev auth status --json` and compares the account, team and
expiry with the recorded state. It warns before setup, update, repair or a
relocation would touch the token. A changed token hash or a missing state target
is a `FAIL`.

## Exit codes

`0` when no critical check is missing; `1` when a critical check fails. `WARN`
lines are advice.

## Next

`idev next` is the shorter setup view: it prints only the steps and the one
command to run next. A missing host-floor item shows as `idev system plan`, not
a package command. Use it before retrying a failed command.
