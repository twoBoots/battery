# Proposal: Synchronize Cooper Baseline vs Full Repository Modes & Upstream Skills

## Rationale
Upstream [Cooper](https://github.com/twoBoots/cooper) has merged three functional updates since Battery's last sync (Cooper v1.2.0):

1. **Claude Code Bridge Scaffolding (`twoBoots/cooper#27`)**: Updates `cooper-setup` to document and scaffold `CLAUDE.md` (`@AGENTS.md`) and `.claude/skills` symlinks.
2. **Living Files Stand Alone (`twoBoots/cooper#29`)**: Enforces that living specifications and workflow docs describe current system state without transient track/PR/delta history.
3. **Configurable Repository Modes (`baseline` vs `full`, `twoBoots/cooper#32`)**: Introduces `.cooper/config.json` with `baseline` as the default mode (no `.cooper/tracks.md` or `.cooper/archive/` on `main`, pre-merge spec-delta application and track cleanup) and `full` as an explicit audit opt-in, updating all 6 Cooper skills, `COOPER.md`, `workflow.md`, and `install.sh --mode baseline|full`.

As both a consumer of Cooper and a multi-barrel orchestrator embedding canonical Cooper templates in `internal/framework/templates/`, Battery must synchronize its project-local skills, embedded framework templates, installer flag forwarding, and documentation to stay aligned with upstream Cooper.

## Scope Boundaries

### In Scope
- Sync all 6 project-local Cooper skills (`.agents/skills/cooper-*/SKILL.md`) and embedded framework templates (`internal/framework/templates/skills/cooper-*/SKILL.md`).
- Sync `.cooper/COOPER.md`, `.cooper/definition/workflow.md`, and their embedded counterparts (`internal/framework/templates/docs/COOPER.md`, `internal/framework/templates/definition/workflow.md`).
- Add `--mode baseline|full` / `--mode=baseline|full` flag parsing and forwarding in `install.sh` to upstream `cooper/install.sh`, with invalid-mode rejection and E2E tests in `cmd/installer_e2e_test.go`.
- Update `docs/multi-barrel-track-dispatch.md` to document `baseline` (pre-merge spec-delta application and track cleanup) vs `full` (archive) completion behavior.
- Add explicit `.cooper/config.json` (`{"mode": "full"}`) for Battery's own repository.
- Add guard/parity tests in `internal/framework/framework_test.go` and update living capability specs (`.cooper/specs/documentation/spec.md`, `.cooper/specs/barrel-config/spec.md`).

### Out of Scope
- Updating `internal/track/locate.go` and `internal/track/status.go` to infer merged status for `baseline`-mode barrels without `.cooper/archive/` (deferred to a separate track).
- Migrating Battery's own repository from `full` mode to `baseline` mode.
