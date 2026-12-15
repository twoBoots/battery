# Implementation Plan: Synchronize Cooper Baseline vs Full Repository Modes & Upstream Skills

## Phase 1: Skills, Reference Manuals & Embedded Templates Sync
- [x] Task 1.1: Add TDD parity & mode-awareness tests in `internal/framework/framework_test.go` (Red) (f0b6378)
  - [x] Sub-task: Add `TestFramework_BaselineModeAwareness` verifying embedded skills, `COOPER.md`, and `workflow.md` reference `.cooper/config.json` and `baseline`/`full` modes
  - [x] Sub-task: Add parity check ensuring `internal/framework/templates/docs/COOPER.md` and `internal/framework/templates/definition/workflow.md` match `.cooper/COOPER.md` and `.cooper/definition/workflow.md`
- [x] Task 1.2: Sync all 6 Cooper skills in `.agents/skills/` and `internal/framework/templates/skills/` (Green) (f0b6378)
- [x] Task 1.3: Sync `.cooper/COOPER.md`, `.cooper/definition/workflow.md`, and their embedded templates in `internal/framework/templates/` (Green) (f0b6378)
- [x] Task 1.4: Add explicit `.cooper/config.json` (`{"mode": "full"}`) for Battery repository (f0b6378)
- [x] Task 1.5: Phase 1 Verification & Checkpoint [checkpoint: 3baa23f]

## Phase 2: Installer `--mode` Flag Forwarding
- [x] Task 2.1: Write E2E tests in `cmd/installer_e2e_test.go` for `--mode baseline`, `--mode full`, and invalid `--mode` rejection (Red) (fa9729b)
- [x] Task 2.2: Implement `--mode` / `--mode=` parsing, validation, and forwarding to `cooper/install.sh` in `install.sh` (Green) (fa9729b)
- [x] Task 2.3: Refactor and verify `go test ./cmd/...` passes cleanly (Refactor) (fa9729b)
- [x] Task 2.4: Phase 2 Verification & Checkpoint [checkpoint: 3baa23f]

## Phase 3: Documentation, Living Spec Promotion & Final Verification
- [x] Task 3.1: Update `docs/multi-barrel-track-dispatch.md` Step 5 for `baseline` vs `full` modes and pre-merge spec-delta application (add70be)
- [x] Task 3.2: Promote spec deltas into `.cooper/specs/documentation/spec.md` and `.cooper/specs/barrel-config/spec.md` (add70be)
- [x] Task 3.3: Run full Go test suite (`go test -race -cover ./...`) and Node docs test suite (`npm test`) (add70be)
- [x] Task 3.4: Phase 3 Verification & Checkpoint [checkpoint: 3baa23f]
