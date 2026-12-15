# Technical Design: Synchronize Cooper Mode-Aware Rationale Links

## 1. Assets Synced from Cooper `e2336f7bdd7a75ec15588bfb2f627ae198c11aeb`

| Cooper Source | Local Workspace Path | Embedded Framework Template Path |
| :--- | :--- | :--- |
| `skills/cooper-new-track/SKILL.md` | `.agents/skills/cooper-new-track/SKILL.md` | `internal/framework/templates/skills/cooper-new-track/SKILL.md` |
| `skills/cooper-rfc/SKILL.md` | `.agents/skills/cooper-rfc/SKILL.md` | `internal/framework/templates/skills/cooper-rfc/SKILL.md` |
| `skills/cooper-implement/SKILL.md` | `.agents/skills/cooper-implement/SKILL.md` | `internal/framework/templates/skills/cooper-implement/SKILL.md` |
| `skills/cooper-review/SKILL.md` | `.agents/skills/cooper-review/SKILL.md` | `internal/framework/templates/skills/cooper-review/SKILL.md` |
| `skills/cooper-setup/SKILL.md` | `.agents/skills/cooper-setup/SKILL.md` | `internal/framework/templates/skills/cooper-setup/SKILL.md` |
| `.cooper/definition/workflow.md` | `.cooper/definition/workflow.md` | `internal/framework/templates/definition/workflow.md` |

Files are copied verbatim with `git show <sha>:<path>` so bytes match upstream exactly. Battery's embedded `workflow.md` mirrors Cooper's own `.cooper/definition/workflow.md` (the variant carrying the interactive question and native file tool rules), not Cooper's `templates/workflow.md`. Both upstream files receive the same Rationale Links change in the PR, so the existing parity source is kept.

`.claude/skills` is a symlink to `.agents/skills`, so no separate copy exists.

## 2. Parity & Regression Tests (`internal/framework/framework_test.go`)
- Existing `TestFramework_SkillsParityWithInstalled` and `TestFramework_DocsAndWorkflowParity` keep embedded and installed copies in lockstep.
- Add `TestFramework_ModeAwareRationaleLinks`:
  - `definition/workflow.md` MUST contain the `full` mode archive example and the `baseline` mode commit permalink example.
  - `skills/cooper-new-track`, `skills/cooper-rfc`, `skills/cooper-implement`, `skills/cooper-review`, and `skills/cooper-setup` MUST contain the clause "a commit permalink to the file + exact heading name, never a `.cooper/archive/` path".
  - `skills/cooper-review` and `skills/cooper-setup` MUST flag `.cooper/archive/` links in `baseline` mode.
- Verification also byte-compares every synced file against the pinned Cooper SHA.

## 3. Living Spec
Add a scenario to the `documentation` capability under "Repository Modes (`baseline` vs `full`) & Living Files Stand Alone" covering mode-aware rationale links.
