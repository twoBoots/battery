# Spec Delta: Framework Documentation & Guidelines

## Capability: `documentation`

### Requirement: Repository Modes (`baseline` vs `full`) & Living Files Stand Alone
+ Cooper and Battery skills, embedded framework templates, and workflow guides SHALL support configurable repository modes (`baseline` default and `full` audit opt-in) configured in `.cooper/config.json` and enforce the "Living Files Stand Alone" principle.
+
+ #### Scenario: Embedded Framework Templates & Skills Parity
+ - GIVEN the canonical Cooper templates embedded in `internal/framework/templates/`
+ - WHEN `TestFramework_SkillsParityWithInstalled` and framework parity tests execute
+ - THEN all 6 embedded Cooper skills, `COOPER.md`, and `workflow.md` MUST match the repository's `.agents/skills/`, `.cooper/COOPER.md`, and `.cooper/definition/workflow.md`
+ - AND they MUST document `.cooper/config.json`, `baseline` vs `full` repository modes, and pre-merge spec-delta application.
+
+ #### Scenario: Multi-Barrel Dispatch Documentation Mode Accuracy
+ - GIVEN `docs/multi-barrel-track-dispatch.md` describing barrel track completion
+ - WHEN a developer or agent reads Step 5 (Merge, Living Spec Integration & Teardown)
+ - THEN it MUST describe pre-merge spec-delta integration into `.cooper/specs/<capability>/spec.md`
+ - AND it MUST distinguish `baseline` mode (deleting `.cooper/active/<track_id>/` in the final pre-merge commit) from `full` mode (archiving to `.cooper/archive/<track_id>/`).
