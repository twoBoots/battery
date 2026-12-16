# Technical Design: Sync Cooper Reuse Before Building & Pre-PR Track Finalisation

## Architecture Overview
Battery maintains canonical upstream Cooper templates embedded in Go via `internal/framework/templates/` and mirrors them into `.agents/skills/` and `.cooper/` with strict byte-level parity enforced by `internal/framework/framework_test.go`. This track updates both copies in lockstep with upstream `twoBoots/cooper` PR #37 and PR #38, aligns Battery's multi-barrel dispatch guide and living documentation spec, and adds automated regression guards.

## Component Changes

### 1. Embedded Cooper Skills & Installed Mirrors
Both `internal/framework/templates/skills/<skill>/SKILL.md` and `.agents/skills/<skill>/SKILL.md` will be updated identically:
- **`cooper-new-track/SKILL.md`**:
  - Add the `Reuse check` bullet under `design.md` (three-tier lookup order: codebase -> preferred libraries -> declared dependencies; `Reuse check: none` for tracks adding no new helpers).
  - Change Section 5 `baseline` mode deletion wording from `deleted in the final pre-merge commit` to `deleted before opening the pull request`.
- **`cooper-review/SKILL.md`**:
  - Add Section 3 item `6. Reuse Before Building Compliance` and the `Reuse Check` row in the Verification Matrix.
  - Reorder Section 4.2 to `Pre-PR Finalisation & Pull Request Preparation (gh pr create)`: draft `prbody.md` outside the repository (distilling `proposal.md` and `design.md` before deletion in `baseline` mode), create the Pre-PR Finalisation Commit (sync `origin/main`, apply `spec-deltas/`, delete or archive `.cooper/active/<track_id>/`), push the branch, then run `gh pr create` and remove `prbody.md`. Note that PR review fixes commit directly to the branch (and `.cooper/specs/` if requirements change) without recreating `.cooper/active/<track_id>/`.
- **`cooper-implement/SKILL.md`**:
  - Update Section 4 handoff to clarify that `cooper-review` handles pre-PR finalisation and PRs must not be opened before applying `spec-deltas/` and cleaning up/archiving `.cooper/active/<track_id>/`.
- **`cooper-setup/SKILL.md`**:
  - Update Section 2.6 `baseline` mode description (`deleted before opening the pull request`) and workflow scaffolding summary (`pre-PR spec-delta application and track cleanup in both modes`).

### 2. Framework Manuals & Workflow Templates
Both `internal/framework/templates/` and `.cooper/` mirrors will be updated identically:
- **`docs/COOPER.md` & `.cooper/COOPER.md`**:
  - Update Section 6 (`Code Review, Pull Request & Teardown`) to draft the PR body, execute the pre-PR finalisation commit (applying Spec Deltas and deleting/archiving `.cooper/active/<track_id>/`), push, then open the PR.
- **`definition/workflow.md` & `.cooper/definition/workflow.md`**:
  - Update Guiding Principle 13 (`Repository Mode`) for pre-PR deletion in `baseline` mode.
  - Add Guiding Principle 14 (`Reuse Before Building`) with the strict three-tier lookup order.
  - Reorder `Track Finalization (PR & Teardown)` to execute Version Bump -> Pre-PR Finalization Commit & Spec Delta Integration -> Push Branch -> Open Pull Request (`gh pr create`) -> Teardown Worktree.

### 3. Multi-Barrel Documentation & Living Spec
- **`docs/multi-barrel-track-dispatch.md`**:
  - Update Step 5 (`Merge, Living Spec Integration & Teardown`) to document pre-PR finalisation before opening each barrel's PR (distilling `proposal.md` and `design.md` into the PR body before deleting `.cooper/active/<track_id>/` in `baseline` mode, or archiving to `.cooper/archive/<track_id>/` in `full` mode).
- **`.cooper/specs/documentation/spec.md`**:
  - Promote the Spec Delta updating `Requirement: Repository Modes (baseline vs full) & Living Files Stand Alone` for pre-PR finalisation and adding `Requirement: Reuse Before Building`.

### 4. Automated Regression Tests
- **`internal/framework/framework_test.go`**:
  - Add `TestFramework_ReuseBeforeBuilding` verifying the three-tier lookup order in `workflow.md` and required Reuse Before Building phrases in `cooper-new-track` and `cooper-review`.
  - Add `TestFramework_PrePRTrackFinalisation` verifying pre-PR wording, ordering (`Pre-PR Finalisation Commit` / `Pre-PR Finalization Commit` / `pre-PR finalisation commit` before `gh pr create`), and zero stale `pre-merge` / `through review fixes` phrases across embedded skills, `COOPER.md`, and `workflow.md`.
- **`tests/docs-guides.test.mjs`**:
  - Add a documentation test verifying `docs/multi-barrel-track-dispatch.md`, `.cooper/COOPER.md`, and `.cooper/definition/workflow.md` document pre-PR finalisation without stale `pre-merge` phrasing.

## Reuse check
Reuse check: none
