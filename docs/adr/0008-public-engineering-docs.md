# Public engineering docs, private agent entry

The old `docs/internal/` tree is a second source of truth and conflicts with the Matt Pocock flow. Durable engineering docs move into the public repo: `CODING_STANDARDS.md` for `/code-review`, `GLOSSARY.md` for language, `docs/adr/` for decisions, `docs/UPSTREAM.md` for the port procedure, and `docs/EXPO-CLI.md` for the Expo adapter. `docs/agents/` holds the tracker, triage and domain configuration. Only `AGENTS.md` stays private, because it is the per-checkout agent entry. `docs/internal/` is deleted, and `internal-sync` no longer carries docs.

## Consequences

- One source of truth for every durable rule.
- The public repo gains development docs but no secrets or private review notes.
- The private overlay is one file, so a sync cannot restore deleted docs.
