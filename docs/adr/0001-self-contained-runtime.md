# Self-contained runtime

idev must run on a host with no package installation and no `sudo`. Every runtime dependency — Swift, Python, Node, Ruby, git, OpenSSL, libimobiledevice, usbmuxd, zip, rsync, make and the static helpers — lives under `$IDEV_HOME`. `idev setup` writes only there. `idev system plan` becomes a host-floor report, not an installer. The host floor is Linux, glibc, `/bin/sh` with coreutils, and USB access already granted. External storage is supported by a relocatable root and a bind-mount fallback; when the root is absent, idev fails closed.

> Amended by ADR 0009: an adequate host tool is preferred and linked into
> `$IDEV_HOME`; the private tree is the fallback. `--private` restores the
> fully isolated plan described here.

## Consequences

- Releases are larger and must cover `x86_64` and `aarch64`.
- xtool, the Darwin tools and the helper binaries ship prebuilt; building from source would reintroduce system headers.
- USB permission is a host policy, not something idev can grant without a privileged helper.
- TUN-based features are not available by default; userspace Tailscale is the supported path.
