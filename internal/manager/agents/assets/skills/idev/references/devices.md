# Devices, tunnels and signing

## List

```bash
idev devices
idev devices --json
```

The JSON form is:

```json
[{"name":"iPad","connection":"usb","udid":"00008103-..."}]
```

Use the UDID explicitly when more than one device is connected. Do not assume
the first device is the user's target.

## Install, launch, remove

```bash
idev install-app --bundle /path/App.app --bundle-id com.example.app
idev install-app --bundle /path/App.ipa --bundle-id com.example.app --udid <udid>
idev launch-app --bundle-id com.example.app --udid <udid>
idev uninstall-app --bundle-id com.example.app --udid <udid>
```

`install-app` signs with xtool, installs, and launches. `--dev-server-url` sets
the initial dev-server URL for a dev client. `launch-app` resolves the signed
installed identifier; `XTL-<team>.<id>` is that value, not a new App ID.

## Apple TV over a userspace tunnel

```bash
idev tvos pair
idev tvos status --json
idev tvos install --bundle App.app --bundle-id com.example.app --udid <remote-id>
idev tvos launch --bundle-id com.example.app --udid <remote-id>
```

The default is pymobiledevice3's in-process userspace RemotePairing tunnel: no
TUN, no root, no daemon. `--udid` (alias `--pairing-id`) is the identifier of the
`remote_<id>.plist` pairing record, not the hardware UDID. Use
`--tunnel UDID` or `--tunnel UDID@HOST:PORT` for a tunneld that already exists.
A privileged kernel tunneld is a manual exception; idev never installs or starts
its unit. Real install/launch needs a paired Apple TV with Developer Mode.

## Device run

```bash
idev device-run
idev device-run --lldb
idev device-run --attach
idev device-run --rsd HOST PORT App.ipa --console 30
idev device-run --rsd HOST PORT App.ipa --symbolicate ./crashes
idev ips-symbolicate ./crashes/Report.ips --binary Payload/App.app/App
```

`device-run` is the apple-tools helper and needs the Darwin SDK and the private
pymobiledevice3 venv. The USB default and the `--lldb` userspace tunnel need no
root. `--lldb` runs a cached LLDB shadow so Swift `p`, `po` and `expression`
work; `LLDB_PLAIN=1` opts out. `--attach` implies `--lldb` and skips
build/install. Console and symbolication need `--rsd` or `--over-tailnet`.
`--sudo` and the tailnet TUN tunnel are explicit privileged exceptions, never
the default.

## Tailnet tunnel

```bash
idev tailnet-tunnel pair
idev tailnet-tunnel 100.x.y.z --hold 600
idev tailnet-tunnel 100.x.y.z --port 49152 --udid <udid>
```

`pair` writes a host-independent pairing record over USB. The second form opens
a RemotePairing tunnel to the phone's tailnet address, scanning the default
port range unless `--port` is given, and holds it for `--hold` seconds.

## Account

```bash
idev auth status --json
```

`status` prints the parsed account state; the token never displays. idev auth
is read-only: never run `xtool auth` login or logout, and never rotate or
rewrite the token. `idev auth migrate` moves the token and pairing records
under `$IDEV_HOME/state`; `idev auth confirm` removes the backup. The user
signs in through xtool directly only when needed. Never ask the user for their
Apple ID password or 2FA code in chat.

## Rules

- xtool is the only signer and provisioner.
- A free Apple ID signs a 7-day development build; a paid team is required for
  distribution, push, and TestFlight.
- Do not create or change a bundle ID without explicit approval.
- If the device does not appear, check USB trust and Developer Mode before
  changing anything.
- `idev doctor` reports device and auth checks; `idev next` shows the setup step
  that is missing.
