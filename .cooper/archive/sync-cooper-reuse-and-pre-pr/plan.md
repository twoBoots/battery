# Implementation Plan: Sync Cooper Reuse Before Building & Pre-PR Track Finalisation

## Phase 1: Regression Tests & Cooper Templates/Skills Sync
- [x] Task: Add Go and Node regression tests for Reuse Before Building and Pre-PR Track Finalisation (Red) (151dc9b)
  - [x] Sub-task: Add `TestFramework_ReuseBeforeBuilding` and `TestFramework_PrePRTrackFinalisation` in `internal/framework/framework_test.go`
  - [x] Sub-task: Add pre-PR finalisation documentation regression test in `tests/docs-guides.test.mjs`
  - [x] Sub-task: Run `go test ./internal/framework/...` and `CI=true npm test` to confirm new tests fail (Red)
- [x] Task: Sync embedded Cooper skills, `COOPER.md`, `workflow.md`, mirrors, and multi-barrel docs (Green) (151dc9b)
  - [x] Sub-task: Sync `cooper-new-track`, `cooper-review`, `cooper-implement`, and `cooper-setup` SKILL.md in `internal/framework/templates/skills/` and `.agents/skills/`
  - [x] Sub-task: Sync `COOPER.md` and `workflow.md` in `internal/framework/templates/` and `.cooper/`
  - [x] Sub-task: Update `docs/multi-barrel-track-dispatch.md` Step 5 for pre-PR finalisation
  - [x] Sub-task: Run `go test -count=1 -cover ./...`, `go vet ./...`, and `CI=true npm test` to confirm all tests pass (Green)
- [x] Task: Phase 1 Verification & Checkpoint [checkpoint: 3440194]
  - [x] Sub-task: Run `git fetch origin main` and verify workflow/spec sync
  - [x] Sub-task: Execute full test suite (`go test -count=1 -cover ./...`, `go vet ./...`, `CI=true npm test`) and verify coverage >80%
  - [x] Sub-task: Present manual verification plan and await user confirmation
  - [x] Sub-task: Commit phase checkpoint with Git Note and push to remote
