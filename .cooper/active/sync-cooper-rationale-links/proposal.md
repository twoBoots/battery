# Proposal: Synchronize Cooper Mode-Aware Rationale Links

## Rationale
Upstream [Cooper](https://github.com/twoBoots/cooper) PR `twoBoots/cooper#35` (branch `baseline-rationale-links`) makes the "Living Files Stand Alone" rationale-link guidance mode-aware:

1. **`workflow.md` Rationale Links item**: `full` mode keeps the `.cooper/archive/<track_id>/design.md#<Heading Name>` example. `baseline` mode, which has no `.cooper/archive/` and deletes track files before merge, links a commit permalink to the file at a pushed commit that still carries it, plus the exact heading name.
2. **Skills**: `cooper-new-track`, `cooper-rfc`, `cooper-implement`, `cooper-review`, and `cooper-setup` gain matching clauses (permalink form in `baseline` mode, review and setup flag `.cooper/archive/` links in `baseline` mode, and setup rewrites archive links when switching `full` to `baseline`).

Battery embeds Cooper's skills, `COOPER.md`, and Cooper's own `.cooper/definition/workflow.md` byte-identically in `internal/framework/templates/`, and keeps installed copies in `.agents/skills/` (exposed to Claude Code through the `.claude/skills` symlink) and `.cooper/definition/workflow.md`. These copies must follow upstream.

## Upstream Pin
- **Cooper PR:** `twoBoots/cooper#35` (open, not merged at sync time)
- **Synced SHA:** `e2336f7bdd7a75ec15588bfb2f627ae198c11aeb` (head of `baseline-rationale-links`)
- **Merge order:** This track must merge after Cooper PR #35. If PR #35 changes before it merges, re-sync from its new head.

## Scope Boundaries

### In Scope
- Sync the 5 changed skills in `.agents/skills/` and `internal/framework/templates/skills/` from the pinned SHA.
- Sync `.cooper/definition/workflow.md` and `internal/framework/templates/definition/workflow.md` from the pinned SHA.
- Add a parity regression test in `internal/framework/framework_test.go` pinning the mode-aware rationale-link wording.
- Update the `documentation` living capability spec.

### Out of Scope
- `cooper-status` and `COOPER.md`: unchanged by the upstream PR, already byte-identical with Cooper.
- Rewriting rationale links in Battery's own living files: Battery runs in `full` mode, so `.cooper/archive/` links stay valid.
- Cooper's own validator and CLI tests from the upstream PR (Cooper-internal, no Battery counterpart).
