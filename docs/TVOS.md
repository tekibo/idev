# Apple TV: install and launch over a userspace tunnel

`idev tvos` installs and launches a signed tvOS app over pymobiledevice3's
in-process **userspace** RemotePairing tunnel. This path creates no TUN device,
needs no root, and starts no daemon. Build and sign the app first; the
multi-platform flow is in [INSTALL.md](INSTALL.md#tvos-watchos-and-visionos).

## Prerequisites

- The private Python and pymobiledevice3 venv: `idev setup --pymobile`.
- A signed tvOS `.app` or `.ipa` (see `idev xtool dev build --triple
  arm64-apple-tvos` and `idev xtool-mp sign`).
- Developer Mode enabled on the Apple TV.
- The Apple TV and this host on the same network for the default userspace
  transport. Cross-subnet hosts need a tunneld they can reach (`--tunnel`).

`idev doctor` reports `private.tvos_tunnel` (private venv, userspace
capability, tunneld probe, pairing records) and `private.tvos_device`
(reachable RemotePairing identifiers). It never starts a tunnel.

## Pair once

```bash
idev tvos pair
```

Pairing is a network flow: the Apple TV shows a PIN, and pymobiledevice3 writes
a `remote_<id>.plist` record under the private pairing state
(`$IDEV_HOME/state/pymobiledevice3`, exposed as `~/.pymobiledevice3` by
`idev auth migrate`). The identifier in that file is the `--udid` value for
install and launch; it is not the hardware UDID. The record is a credential:
treat it like an SSH key and never commit or paste it.

## Status

```bash
idev tvos status
idev tvos status --json
```

The status reports:

| Field | Meaning |
|---|---|
| `pymobile`, `python` | Expected private venv paths |
| `version` | pymobiledevice3 version |
| `userspace` | The pinned CLI advertises `--remotepairing` |
| `tunneld`, `tunneld_reachable` | Shared tunneld probe (`IDEV_TUNNELD`, default `127.0.0.1:49151`); optional |
| `pairing_records` | `remote_*.plist` files in the private state |
| `pairing_ids` | Identifiers from those records; these are the `--udid` values for userspace install and launch |
| `devices`, `device_reachable` | RemotePairing devices that answered a bonjour browse |

`--no-browse` skips the one-second network probe. A missing private venv is an
error with the expected path and the `idev setup --pymobile` hint.

## Install and launch

```bash
idev tvos install --bundle App.app --bundle-id com.example.app --udid <remote-id>
idev tvos launch --bundle-id com.example.app --udid <remote-id>
```

Each command opens the userspace tunnel, runs one pymobiledevice3 command, and
closes it:

```text
pymobiledevice3 apps install App.app --remotepairing --udid <remote-id>
pymobiledevice3 developer dvt launch com.example.app --kill-existing --remotepairing --udid <remote-id>
```

`developer dvt` needs Developer Mode only; it does not need a mounted developer
disk image. `--dev-server-url` adds `--initialUrl` to the launch arguments.

## Existing tunneld (still no root here)

If another host already runs a tunneld next to the Apple TV, connect to it
instead of browsing:

```bash
idev tvos install --bundle App.app --bundle-id com.example.app \
  --tunnel <remote-id>@build-host:49151
```

`--tunnel` is the pymobiledevice3 `UDID` / `UDID@HOST:PORT` form. The tunnel
interface is bridged through tunneld's WebSocket, so this works across
subnets, a container boundary, or an SSH port-forward. It does not require
root on this host. `--udid` and `--tunnel` are mutually exclusive.

## Privilege boundary

The default path is userspace: no `sudo`, no TUN, no service unit. The
privileged kernel-TUN tunneld is an **explicit manual exception**, for a host
that must share one tunnel with tools that only understand `--rsd`:

- The payload ships
  `$IDEV_HOME/apple-tools/tools/systemd/pymobiledevice3-tunneld.service.in`
  as a template and documentation only.
- idev never installs, enables, starts, stops or removes that unit, and never
  runs a privileged command.
- Installing the unit, or running `pymobiledevice3 ... --tunnel` against a
  root-owned tunneld, is a manual host-admin step outside the idev contract.

`idev tailnet-tunnel` and `idev device-run --over-tailnet` are the separate
explicit privileged exceptions documented in [OVER-TAILNET.md](OVER-TAILNET.md).
None of these is the default. Wireless iOS 26 installs remain out of scope and
are not implemented by `idev tvos`.

## Troubleshooting

| You see | Meaning | Fix |
|---|---|---|
| `private pymobiledevice3 tunnel is not installed` | The private venv is absent | `idev setup --pymobile` |
| `no --remotepairing userspace transport` | An older venv is installed | `idev setup --pymobile` |
| `no Apple TV answered on the local network` | Bonjour cannot reach the TV | Check Wi-Fi/Ethernet and the same subnet; use `--tunnel` for a routed tunneld |
| Pairing record not found | The TV was never paired, or the record is not in the private state | `idev tvos pair`; run `idev auth status --json` |
| `--udid` names the wrong device | The value is the RemotePairing identifier | Read it from `idev tvos status --json` (`devices`) or `remote_<id>.plist` |
| Install refuses with the hardware UDID | `--udid` takes the RemotePairing record identifier, not the hardware UDID | Use the identifier from the record |

A real install and launch need an Apple TV with Developer Mode and a paired
record. The verification matrix records the command/fixture proof separately
from the real-device row; this host has no Apple TV.
