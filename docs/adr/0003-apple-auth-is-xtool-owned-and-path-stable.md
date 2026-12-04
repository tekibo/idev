# Apple auth is xtool-owned and path-stable

xtool reads its Apple ID token only from `~/.config/xtool/data/XTLAuthToken` and ignores `XDG_CONFIG_HOME`. idev does not have its own account layer, and must not add one: x86sim's account layer signs out often, while idev's xtool token has stayed valid for months. The token and the pymobiledevice3 pairing records are auth state. idev never runs `xtool auth` login or logout during setup, update, repair or relocation; it runs `status` only.

To keep the state inside `$IDEV_HOME`, the directories are moved with a copy → verify → swap → verify → rollback sequence and exposed at their hardcoded paths through a symlink or bind mount. If the volume is absent, idev fails closed with “mount the idev volume” instead of letting xtool see an empty config.

The base keeps idev's xtool pin `7cc56c3`. The x86sim xtool pin `0a2b5d0` is allowed only in the multi-platform phase, after the same auth check passes.

## Consequences

- The bind mount is a host shim, not an optional convenience.
- A move to another machine is not promised; a move to another volume on the same host is.
- Every phase carries an auth regression gate.
