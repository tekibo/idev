# Multi-platform pins come from the x86sim forks

Upstream HEAD's pins build iOS only. tvOS, watchOS and visionOS need the x86sim fork set: `xtool 0a2b5d0`, SDK stamp `epoch=6,darwinTools=1.2.0-x86sim.1,oam=1.4.1`, and the matching Darwin tools and AssetKit. These pins are adopted in the multi-platform phase, not in the self-contained base. The base stays on idev's `7cc56c3` so the auth path and the signing loop do not change. The pin bump passes the auth gate first, then the Apple TV device gate where hardware exists; watchOS and visionOS are build and sign only, as upstream.

## Consequences

- The SDK is rebuilt, so the phase is a separate release.
- The x86sim xtool fork is a candidate, not a default.
- The verification matrix marks tvOS, watchOS and visionOS evidence separately.
