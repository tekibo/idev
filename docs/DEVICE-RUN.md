# Device run: LLDB, console and symbolication

`idev device-run` drives the apple-tools helper from the project directory (the
one with `xtool.yml`). It builds and installs with xtool, then runs one of the
debug flows. The USB default and `--lldb`'s userspace tunnel need no root.

## LLDB with Swift expressions

```bash
idev device-run --lldb
idev device-run --attach
```

`--lldb` stops the running app, installs the new build, launches it suspended
and attaches, so startup breakpoints hit. `--attach` implies `--lldb` and only
debugs the app already on the device.

Linux LLDB cannot find an Xcode Swift resource dir for an iOS target, so Swift
`p`, `po` and `expression` normally fail with `missing required module
'SwiftShims'` or a corrupted precompiled module. `tools/lldb-ios-shadow.sh`
builds a cached shadow toolchain under `$IDEV_HOME/cache/lldb-ios` that uses
the SDK's `XcodeDefault.xctoolchain/usr/lib/swift` resource dir. `device-run`
runs that lldb and sets `target.sdk-path` to the iPhoneOS SDK. The first run
builds the shadow (about 230 MB of hard links or copies); later runs reuse it
until the toolchain or SDK changes.

| Variable | Effect |
|---|---|
| `LLDB_PLAIN=1` | Keep the toolchain lldb. `frame variable` still works; expressions do not. |
| `LLDB_CMDS` | Extra LLDB commands after the attach, one per line. |
| `LLDB_LOAD_LEVEL` | `minimal` (default, fast) or `complete` (full system symbols, minutes). |
| `LLDB_PYTHONHOME` | A CPython matching the lldb build, when the host has none. |

`--sudo` replaces the in-process userspace tunnel with a root kernel tunnel and
`debugserver lldb`. That is the explicit privileged exception, for hosts where
`mount-personalized` refuses to run unprivileged. It is never the default.

## Console streaming

```bash
idev device-run --rsd HOST PORT App.ipa --console 30
idev device-run --over-tailnet 100.x.y.z App.ipa --console=30
```

`--console [SECONDS]` launches the installed app with `developer dvt launch
--stream` and prints its stdout and stderr for the window (20 seconds by
default). It then reports `running after N s: yes/no`, reports whether the
stream contains an uncaught exception or `Terminating app`, and stops the app.
A fatal line is a report about the app, not an error of the helper. A launch
that never starts exits non-zero. Ctrl-C stops the app and exits 130.

Console streaming needs an RSD address, so it works with `--rsd` and
`--over-tailnet`, not with the USB default. The helper only streams the bundle
id it just installed; a same-named app already on the device is refused.

## Crash symbolication

```bash
idev device-run --rsd HOST PORT App.ipa --symbolicate ./crashes
idev ips-symbolicate ./crashes/Report.ips --binary Payload/App.app/App
```

`--symbolicate [DIR]` pulls the phone's crash reports into `DIR` (default
`./crash-<utc-timestamp>`) and prints each one through
`tools/ips-symbolicate.py`, with the app executable and every Mach-O under
`Frameworks/` as `--binary`. Only a failed pull exits non-zero. The same work
is available as the first-class `idev ips-symbolicate` command. See
[CRASH-SYMBOLICATION.md](CRASH-SYMBOLICATION.md) for the report and symbol
limits.

## RSD and tailnet limits

`--rsd HOST PORT PKG` works with an RSD address you already hold: the one
printed by `sudo pymobiledevice3 lockdown start-tunnel`, or by the tailnet
helper. It installs an already-signed `.app` or `.ipa`. xtool's
free-provisioning signature only happens inside `xtool dev run`, so build a
signed package first.

The remote paths are deliberately limited:

- The USB default is the proven path. `--network` (mDNS wireless) is blocked
  for a Linux host on iOS 26 and older: the phone gates RemotePairing per host
  and offers no way to add a Linux host.
- `--over-tailnet` needs iOS 27, Wi-Fi on the phone, Tailscale connected on the
  phone, a TUN device, and a pairing record copied from a one-time USB pairing.
  It is the explicit privileged exception. On cellular only, the RemotePairing
  port is closed.
- A phone that was locked and idle for hours can refuse launches. Unlock it to
  the lock screen before depending on a remote run.
- Console and symbolication need the RSD mode; the USB default does not hold a
  remote address for them.

The tailnet pairing and tunnel flags are in [OVER-TAILNET.md](OVER-TAILNET.md).
Apple TV install and launch over the root-free userspace tunnel are in
[TVOS.md](TVOS.md).

## Device gate

The build, sign, install, launch and LLDB attach steps need a real iPhone with
USB trust and Developer Mode. Without a device, the fixture checks cover the
LLDB shadow, the constructed LLDB command, console plumbing, symbolication and
the help text; the install/launch/attach row is recorded as device-gated.
