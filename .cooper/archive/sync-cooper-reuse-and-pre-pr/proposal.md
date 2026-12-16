# Proposal: Sync Cooper Reuse Before Building & Pre-PR Track Finalisation

## Summary
Synchronize Battery's embedded Cooper framework templates (`internal/framework/templates/`), installed repository mirrors (`.agents/skills/`, `.cooper/`), multi-barrel documentation, living capability specification, and regression test suite with two recently merged `twoBoots/cooper` updates:
1. **Reuse Before Building (`twoBoots/cooper#37`)**: Adds the **Reuse Before Building** guiding principle to `workflow.md`, a required `Reuse check` section in `design.md` (`cooper-new-track`), and a Reuse Before Building compliance audit + Verification Matrix row in `cooper-review`.
2. **Pre-PR Track Finalisation (`twoBoots/cooper#38`)**: Moves track finalisation—applying `.cooper/active/<track_id>/spec-deltas/` into `.cooper/specs/` and deleting (`baseline` mode) or archiving (`full` mode) `.cooper/active/<track_id>/`—from a post-approval pre-merge commit to a pre-PR finalisation commit executed **before** `gh pr create`.

## Motivation & Value
- Keeps Battery's canonical embedded Cooper catalog (`battery_get_template`, `battery_framework_status`) and Battery's own installed skills/workflow aligned with upstream `twoBoots/cooper`.
- Prevents PR diffs in `baseline`-mode barrels from leaking `.cooper/active/<track_id>/` files and ensures living spec diffs are reviewed alongside code in PRs.
- Establishes consistent Reuse Before Building design and review checks across all barrels using Battery's framework templates.

## Scope
- Sync embedded templates in `internal/framework/templates/` and mirrored repo files in `.agents/skills/` and `.cooper/`:
  - `cooper-review/SKILL.md`
  - `cooper-new-track/SKILL.md`
  - `cooper-implement/SKILL.md`
  - `cooper-setup/SKILL.md`
  - `COOPER.md`
  - `workflow.md`
- Update `docs/multi-barrel-track-dispatch.md` Step 5 to describe pre-PR finalisation before opening barrel PRs.
- Update `.cooper/specs/documentation/spec.md` via Spec Delta for pre-PR finalisation and Reuse Before Building requirements.
- Expand Go (`internal/framework/framework_test.go`) and Node (`tests/docs-guides.test.mjs`) regression tests to verify Reuse Before Building, pre-PR finalisation ordering, and absence of stale `pre-merge` phrasing.

## Out of Scope
- Adding the optional `## Preferred Libraries` section to Battery's `.cooper/definition/tech-stack.md` or `internal/techstack/scaffold.go` (`battery barrel init`).
- Changes to `install.sh`, `cooper-rfc`, `cooper-status`, or Battery CLI/MCP command behavior.
