# Phased releases and a public verification matrix

The upstream port and the self-contained base are too large for one release. idev ships one minor per phase, with `1.0.0` for the self-contained base, because the contract changes. One GitHub epic holds the spec; tracer-bullet tickets carry blocking edges. Each feature is recorded in a public verification matrix as `device-verified`, `build-only` or `refused`. Upstream tests and receipts are not vendored; idev keeps its architectural gates and runs the checks itself. The port target is frozen at `32ec8dc` per release; a new upstream HEAD becomes the next release's delta.

## Consequences

- Users see progress and can install each phase.
- The spec, tickets and matrix stay in one place: GitHub.
- No phase ships on “upstream said it works.”
