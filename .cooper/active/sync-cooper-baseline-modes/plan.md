# Implementation Plan: Synchronize Cooper Baseline vs Full Repository Modes & Upstream Skills

## Phase 1: Skills, Reference Manuals & Embedded Templates Sync
- [ ] Task 1.1: Add TDD parity & mode-awareness tests in `internal/framework/framework_test.go` (Red)
  - [ ] Sub-task: Add `TestFramework_BaselineModeAwareness` verifying embedded skills, `COOPER.md`, and `workflow.md` reference `.cooper/config.json` and `baseline`/`full` modes
  - [ ] Sub-task: Add parity check ensuring `internal/framework/templates/docs/COOPER.md` and `internal/framework/templates/definition/workflow.md` match `.cooper/COOPER.md` and `.cooper/definition/workflow.md`
- [ ] Task 1.2: Sync all 6 Cooper skills in `.agents/skills/` and `internal/framework/templates/skills/` (Green)
- [ ] Task 1.3: Sync `.cooper/COOPER.md`, `.cooper/definition/workflow.md`, and their embedded templates in `internal/framework/templates/` (Green)
- [ ] Task 1.4: Add explicit `.cooper/config.json` (`{"mode": "full"}`) for Battery repository
- [ ] Task 1.5: Phase 1 Verification & Checkpoint

## Phase 2: Installer `--mode` Flag Forwarding
- [ ] Task 2.1: Write E2E tests in `cmd/installer_e2e_test.go` for `--mode baseline`, `--mode full`, and invalid `--mode` rejection (Red)
- [ ] Task 2.2: Implement `--mode` / `--mode=` parsing, validation, and forwarding to `cooper/install.sh` in `install.sh` (Green)
- [ ] Task 2.3: Refactor and verify `go test ./cmd/...` passes cleanly (Refactor)
- [ ] Task 2.4: Phase 2 Verification & Checkpoint

## Phase 3: Documentation, Living Spec Promotion & Final Verification
- [ ] Task 3.1: Update `docs/multi-barrel-track-dispatch.md` Step 5 for `baseline` vs `full` modes and pre-merge spec-delta application
- [ ] Task 3.2: Promote spec deltas into `.cooper/specs/documentation/spec.md` and `.cooper/specs/barrel-config/spec.md`
- [ ] Task 3.3: Run full Go test suite (`go test -race -cover ./...`) and Node docs test suite (`npm test`)
- [ ] Task 3.4: Phase 3 Verification & Checkpoint
