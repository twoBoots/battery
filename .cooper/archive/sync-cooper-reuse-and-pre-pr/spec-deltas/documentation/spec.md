# Spec Delta: Framework Documentation & Guidelines

## Capability
`documentation` (`.cooper/specs/documentation/spec.md`)

## Requirements

### Requirement: Repository Modes (`baseline` vs `full`) & Living Files Stand Alone
Cooper and Battery skills, embedded framework templates, and workflow guides SHALL support configurable repository modes (`baseline` default and `full` audit opt-in) configured in `.cooper/config.json` and enforce the "Living Files Stand Alone" principle.

#### Scenario: Embedded Framework Templates & Skills Parity
- GIVEN the canonical Cooper templates embedded in `internal/framework/templates/`
- WHEN `TestFramework_SkillsParityWithInstalled` and framework parity tests execute
- THEN all 6 embedded Cooper skills, `COOPER.md`, and `workflow.md` MUST match the repository's `.agents/skills/`, `.cooper/COOPER.md`, and `.cooper/definition/workflow.md`
- - AND they MUST document `.cooper/config.json`, `baseline` vs `full` repository modes, and pre-merge spec-delta application.
+ - AND they MUST document `.cooper/config.json`, `baseline` vs `full` repository modes, and pre-PR track finalisation (applying spec deltas and deleting or archiving `.cooper/active/<track_id>/` before running `gh pr create`), without stale pre-merge finalisation wording.

#### Scenario: Multi-Barrel Dispatch Documentation Mode Accuracy
- GIVEN `docs/multi-barrel-track-dispatch.md` describing barrel track completion
- WHEN a developer or agent reads the Merge, Living Spec Integration & Teardown section
- - THEN it MUST describe pre-merge spec-delta integration into `.cooper/specs/<capability>/spec.md`
- - AND it MUST distinguish `baseline` mode (deleting `.cooper/active/<track_id>/` in the final pre-merge commit) from `full` mode (archiving to `.cooper/archive/<track_id>/`).
+ - THEN it MUST describe pre-PR spec-delta integration into `.cooper/specs/<capability>/spec.md` before opening each barrel pull request
+ - AND it MUST distinguish `baseline` mode (distilling rationale into the PR description and deleting `.cooper/active/<track_id>/` in the pre-PR finalisation commit) from `full` mode (archiving to `.cooper/archive/<track_id>/` in the pre-PR finalisation commit).

+ ### Requirement: Reuse Before Building
+ Cooper workflow templates and agent skills embedded in Battery SHALL enforce a strict three-tier reuse lookup before authoring new helpers, composables, hooks, components, or utilities, and SHALL require planning and review verification of reuse decisions.
+
+ #### Scenario: Three-Tier Lookup Order in Workflow Policy
+ - GIVEN the embedded `definition/workflow.md` template and installed `.cooper/definition/workflow.md`
+ - WHEN an agent or developer reads the Guiding Principles
+ - THEN it MUST define **Reuse Before Building** checking in strict order: (1) the codebase (existing barrel module or shared workspace package), (2) preferred libraries named in `tech-stack.md` (skipped when empty), and (3) declared dependencies in the project manifest
+ - AND it MUST state that undeclared transitive dependencies do not count until declared and that adding or declaring a dependency is a tech-stack change.
+
+ #### Scenario: Planning and Review Skill Reuse Verification
+ - GIVEN the embedded and installed `cooper-new-track` and `cooper-review` skills
+ - WHEN planning a track in `design.md` and auditing the implementation diff
+ - THEN `cooper-new-track` MUST require a `Reuse check` section in `design.md` (or a one-line `Reuse check: none` when no new helpers are introduced)
+ - AND `cooper-review` MUST audit new helpers against `design.md`'s `Reuse check` and include a `Reuse Check` row in the Verification Matrix.
