# Technical Design: Synchronize Cooper Baseline vs Full Repository Modes & Upstream Skills

## 1. Skills, Reference Manuals & Embedded Templates Sync
Synchronize the following canonical assets from upstream `twoBoots/cooper`:

| Asset | Local Workspace Path | Embedded Framework Template Path |
| :--- | :--- | :--- |
| `cooper-setup` | `.agents/skills/cooper-setup/SKILL.md` | `internal/framework/templates/skills/cooper-setup/SKILL.md` |
| `cooper-new-track` | `.agents/skills/cooper-new-track/SKILL.md` | `internal/framework/templates/skills/cooper-new-track/SKILL.md` |
| `cooper-implement` | `.agents/skills/cooper-implement/SKILL.md` | `internal/framework/templates/skills/cooper-implement/SKILL.md` |
| `cooper-review` | `.agents/skills/cooper-review/SKILL.md` | `internal/framework/templates/skills/cooper-review/SKILL.md` |
| `cooper-rfc` | `.agents/skills/cooper-rfc/SKILL.md` | `internal/framework/templates/skills/cooper-rfc/SKILL.md` |
| `cooper-status` | `.agents/skills/cooper-status/SKILL.md` | `internal/framework/templates/skills/cooper-status/SKILL.md` |
| `COOPER.md` | `.cooper/COOPER.md` | `internal/framework/templates/docs/COOPER.md` |
| `workflow.md` | `.cooper/definition/workflow.md` | `internal/framework/templates/definition/workflow.md` |

### Parity & Regression Tests (`internal/framework/framework_test.go`)
- Existing `TestFramework_SkillsParityWithInstalled`, `TestFramework_NoFabricatedAttestationTemplates`, and `TestFramework_HeadingHierarchy` continue to validate all embedded skills.
- Add `TestFramework_BaselineModeAwareness` verifying embedded `COOPER.md`, `workflow.md`, and skills reference `.cooper/config.json` and `baseline` / `full` repository modes, and `docs/COOPER.md` & `definition/workflow.md` stay in parity with `.cooper/COOPER.md` and `.cooper/definition/workflow.md`.

## 2. Installer `--mode` Flag Forwarding (`install.sh` & `cmd/installer_e2e_test.go`)
- Update argument parsing in `install.sh` (using a `while [ "$#" -gt 0 ]` loop) to support:
  - `--mode baseline` / `--mode full`
  - `--mode=baseline` / `--mode=full`
  - Missing value or invalid value (anything other than `baseline` or `full`) exits non-zero with a clear error message to stderr before mutating the target directory.
- Forward `COOPER_MODE_ARGS` (when `--mode` is provided, or default behavior delegated to Cooper's `install.sh` which defaults to `baseline`) to all 4 Cooper installer invocation paths in `install.sh`:
  - `$SCRIPT_DIR/../cooper/install.sh`
  - `$SCRIPT_DIR/../../cooper/install.sh`
  - `curl ... | bash -s -- ...`
  - `wget ... | bash -s -- ...`
- Add E2E tests in `cmd/installer_e2e_test.go`:
  - `TestInstallScriptE2EForwardCooperModeFull`: runs `install.sh <dir> --non-interactive --mode full` and asserts `.cooper/config.json` has `"mode": "full"` and `.cooper/tracks.md` / `.cooper/archive` exist.
  - `TestInstallScriptE2EForwardCooperModeBaseline`: runs `install.sh <dir> --non-interactive --mode=baseline` and asserts `.cooper/config.json` has `"mode": "baseline"` and `.cooper/tracks.md` / `.cooper/archive` do not exist.
  - `TestInstallScriptE2ERejectInvalidMode`: runs `install.sh <dir> --non-interactive --mode invalid` and asserts non-zero exit with error message.

## 3. Documentation & Repository Configuration
- **`.cooper/config.json`**: Create explicit `{"mode": "full"}` at Battery's repository root so Battery's existing `.cooper/tracks.md` and `.cooper/archive/` layout is explicitly declared rather than inferred.
- **`docs/multi-barrel-track-dispatch.md`**: Update Step 5 ("Merge, Living Spec Integration & Teardown") to document pre-merge spec-delta application and mode-dependent track finalization (`baseline` deletes `.cooper/active/<track_id>/` pre-merge; `full` archives to `.cooper/archive/<track_id>/`).
