# Vendored source

The files in this directory are vendored from the pinned upstream commit in
`internal/platform/config/sources.lock`.

- apple-dev commit: `32ec8dcbdf4c91f8145fa3cf987e0aed4e2bb1f8`
- xtool base: `https://github.com/joshuaswarren/xtool` `7cc56c391a67652e86d164eddbbd62065a26599f`
- xtool multi-platform: `https://github.com/x86sim/xtool` `0a2b5d077d44daf97789573602e8858d2c0e9024`
- OAM: `https://github.com/joshuaswarren/OpenAppleMacros` `cb003a1763b08947dd37376ed8240cbfb4745c32`
- OAM runtime archive: `https://github.com/xtool-org/OpenAppleMacros` `v1.4.1`
- AssetKit: `https://github.com/x86sim/AssetKit` `ef657de4db8f395d5510efe997cecec8f94e2cea`
- Darwin toolset: `https://github.com/x86sim/darwin-tools-linux-llvm` `v1.2.0-x86sim.1` (`b15c86a5b74914caeebddcd0663c4e3d0ff0b0cc`)
- Flutter scripts: `payloads/flutter`

The multi-platform pins live in `apple_dev.multi_platform` and are selected
only by `idev setup --multi-platform` and `idev sdk build`; the base xtool pin
is unchanged. License texts for the prebuilt archives and the built tools are
in `licenses/`.

`tools/systemd/pymobiledevice3-tunneld.service.in` is the upstream tunneld
template, kept for the explicit privileged TUN exception. idev never installs,
enables or starts the unit.

Follow `docs/UPSTREAM.md` to port upstream changes. The user-facing surface
does not show these upstream names.
