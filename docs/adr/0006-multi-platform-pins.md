# Multi-platform pins come from the x86sim forks

Upstream HEAD's pins build iOS only. tvOS, watchOS and visionOS need the x86sim
fork set:

- xtool `x86sim/xtool` `0a2b5d077d44daf97789573602e8858d2c0e9024`, built from
  source (the fork publishes no release archives).
- SDK stamp `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`.
- Darwin toolset `v1.2.0-x86sim.1`, commit
  `b15c86a5b74914caeebddcd0663c4e3d0ff0b0cc`, LLVM submodule
  `71b333ea9f71eac7078d389e991344315b29db53`.
- AssetKit `x86sim/AssetKit` `ef657de4db8f395d5510efe997cecec8f94e2cea`;
  the base `d797d6e` has no `BrandAssetsCompiler`.
- OpenAppleMacros runtime `v1.4.1` from `xtool-org/OpenAppleMacros`.

These pins live in the `apple_dev.multi_platform` section of `sources.lock` and
are used only by the multi-platform phase. The base stays on idev's `7cc56c3`
and `epoch=4,darwinTools=1.1.0,oam=1.4.1`, so the auth path and the signing
loop do not change. The pin bump passes the auth gate first, then the Apple TV
device gate where hardware exists; watchOS and visionOS are build and sign
only, as upstream. The Xcode.xip and the built SDK are never redistributed.

## Consequences

- The SDK is rebuilt, so the phase is a separate release. A slim SDK cannot be
  updated in place; `idev sdk build` asserts the stamp and every platform.
- The x86sim xtool fork is a candidate, not a default. `idev setup
  --multi-platform` installs it beside the base xtool, never over it.
- The verification matrix marks tvOS, watchOS and visionOS evidence separately:
  tvOS install/launch is device-verified only with an Apple TV; watchOS and
  visionOS stay build and sign only.
