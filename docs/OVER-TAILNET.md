# iPhone over Tailscale (no cable, no Mac)

`idev tailnet-tunnel` exposes the apple-tools RemotePairing helper. It reaches
an iPhone on iOS 27 from any host on the tailnet. Pair once over USB, copy the
pairing record to each host, then open a tunnel when needed.

This is not the default device path. USB (`idev device-run`) is the proven,
rootless default. The tailnet tunnel needs a TUN device and therefore runs
itself through `sudo -n`: that is the explicit privileged exception.

## Why the tunnel works

| Door | Port | From a tailnet address |
|---|---|---|
| lockdownd | 62078 | Resets the connection unless the sender is on the phone's own subnet. |
| RemotePairing (`_remotepairing._tcp`) | 49152 in our runs | Answers; the pairing record decides who may use it, not the sender's address. |

Pair-verify against RemotePairing, open the CoreDevice tunnel, then use the
tunnel's RSD address for every command. mDNS does not cross the tailnet, so
the helper takes the phone's tailnet address and scans ports 49152-49167.

## One-time setup (phone on USB)

1. The helper runs on the private pymobiledevice3 venv Python. It uses TCP
   when the interpreter is 3.13+ and QUIC otherwise; no system Python is added.
2. Unlock the phone, plug it in, tap Trust once if asked, and enable Developer
   Mode. Keep the Tailscale app on and signed in.
3. `idev tailnet-tunnel pair`
   This runs `lockdown remotepairing --pair` and writes a host-independent
   record under the private pymobiledevice3 state. The record holds a private
   key: treat it like an SSH key.
4. Copy that record to every host that should reach the phone, or let the
   private `$IDEV_HOME/state/pymobiledevice3` tree be exposed by the auth
   symlink/bind mount. idev never reads or rewrites a real record during
   verification; fixtures cover the plumbing.
5. Find the phone's tailnet address with `tailscale status` (the iOS line).

## Use it

```bash
sudo -v
idev tailnet-tunnel 100.x.y.z --hold 600   # prints: RSD <address> <port>
idev device-run --over-tailnet 100.x.y.z path/to/App.ipa
idev device-run --over-tailnet 100.x.y.z path/to/App.ipa --console 30
```

The tunnel command prints one `RSD <address> <port>` line and holds the tunnel
open. `idev device-run --over-tailnet` starts the tunnel itself, installs and
launches a signed package, and closes the tunnel on exit.

`--console [SECONDS]` and `--symbolicate [DIR]` work with `--over-tailnet`
exactly as with `--rsd`. See [DEVICE-RUN.md](DEVICE-RUN.md).

## What was measured upstream

The upstream project measured this on iOS 27.0.1:

| Phone state | Result from a Linux host off the phone's subnet |
|---|---|
| Cable in, Wi-Fi on | Works: pair-verify, tunnel, info, apps, launch, screenshot, syslog. |
| Cable out, Wi-Fi on, other subnet | Works, same RemotePairing port before and after a Wi-Fi toggle. |
| Cable out, Wi-Fi off, cellular + Tailscale | Fails: RemotePairing ports refuse; the phone itself answers `tailscale ping`. |
| Screen locked | Works; screenshot shows the passcode screen and apps launch behind it. |
| Screen off, locked, idle for hours | Tunnel and screenshot work; launch fails and the screenshot is black. |
| `device-run --over-tailnet App.ipa` | Works: installs and launches a signed ipa, closes the tunnel. |

## Failure modes

| You see | Meaning | Fix |
|---|---|---|
| Every RemotePairing port refused | Phone has no Wi-Fi, or Tailscale is off | Turn Wi-Fi on; check `tailscale status`. |
| `tailscale ping` times out | Tailscale is off on the phone | Open the Tailscale app. |
| Tunnel terminates right after connect | The pairing record does not match this host | Re-copy the record from `idev tailnet-tunnel pair`. |
| `NO_CIPHERS_AVAILABLE` or QUIC unsupported | Interpreter lacks TLS-PSK support | Use the private pymobiledevice3 venv, as the command does. |
| `This command requires root` | The tunnel needs a TUN device | Run through `sudo -v` first; the helper re-executes itself. |

## Limits

- iOS 27 only. The pairing record and the open RemotePairing port are the iOS
  27 flow.
- The phone needs Wi-Fi and the Tailscale VPN running; cellular only closes the
  port.
- The host key file is a credential. Anyone with it and a route to the phone
  can drive it.
- A screenshot shows whatever is on the screen. Treat each screenshot as
  private and delete it after reading it.
- No claim is made about Apple detection or account risk.
- A real pair, install and launch need a device. Fixture checks cover the
  command plumbing and help text; the device rows are device-gated.
