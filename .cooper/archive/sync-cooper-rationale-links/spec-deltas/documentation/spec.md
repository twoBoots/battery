# Spec Delta: Framework Documentation & Guidelines

## Capability: `documentation`

### Requirement: Repository Modes (`baseline` vs `full`) & Living Files Stand Alone
+ #### Scenario: Mode-Aware Rationale Links in Embedded Templates
+ - GIVEN the embedded `definition/workflow.md` and the `cooper-new-track`, `cooper-rfc`, `cooper-implement`, `cooper-review`, and `cooper-setup` skills in `internal/framework/templates/`
+ - WHEN `TestFramework_ModeAwareRationaleLinks` executes
+ - THEN `workflow.md` MUST give a `full` mode rationale-link example using a `.cooper/archive/` path and a `baseline` mode example using a commit permalink plus the exact heading name
+ - AND each listed skill MUST state that `baseline` mode rationale links use a commit permalink to the file plus the exact heading name, never a `.cooper/archive/` path
+ - AND `cooper-review` and `cooper-setup` MUST flag rationale links into `.cooper/archive/` in `baseline` mode.
