# `idev doctor`

`idev doctor` inspects the host, the private runtime, the auth state, the arms,
and the current project. It is read-only.

## Output

Text output groups checks by class and prints `ok`, `WARN`, or `FAIL`, followed
by the next command. `idev doctor --json` is the stable machine-readable form.
Each check includes `id`, `class`, `status`, `fixable_by`, `detail`, `hint`,
`package`, and `critical`.

## What it checks

| Area | Examples |
|---|---|
| Host floor | glibc, `/bin/sh`, coreutils, USB access |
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

## Host floor

`idev system plan` reports the host floor:

- Linux `x86_64` or `aarch64`
- glibc
- `/bin/sh` and coreutils
- USB access for a connected device

It does not print a package command and it never runs `sudo`. A missing item is
a host problem, not an idev install step.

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
command to run next. Use it before retrying a failed command.
