# Implementation Plan: Synchronize Cooper Mode-Aware Rationale Links

Upstream pin: Cooper `e2336f7bdd7a75ec15588bfb2f627ae198c11aeb` (`twoBoots/cooper#35`, branch `baseline-rationale-links`).

## Phase 1: Skills & Workflow Sync
- [x] Task 1.1: Add `TestFramework_ModeAwareRationaleLinks` in `internal/framework/framework_test.go` (Red) (bcaa0b9)
- [x] Task 1.2: Sync the 5 changed skills in `.agents/skills/` and `internal/framework/templates/skills/` from the pinned SHA (Green) (bcaa0b9)
- [x] Task 1.3: Sync `.cooper/definition/workflow.md` and `internal/framework/templates/definition/workflow.md` from the pinned SHA (Green) (bcaa0b9)
- [x] Task 1.4: Byte-compare all synced files against the pinned SHA and run `go test ./internal/framework/...` (Refactor) (bcaa0b9)
- [x] Task 1.5: Phase 1 Verification & Checkpoint [checkpoint: 5da8e60]

## Phase 2: Living Spec Promotion & Final Verification
- [x] Task 2.1: Promote the spec delta into `.cooper/specs/documentation/spec.md` (7d36a65)
- [x] Task 2.2: Run full Go test suite (`go test -race -cover ./...`) and Node docs test suite (`npm test`) (7d36a65)
- [x] Task 2.3: Phase 2 Verification & Checkpoint [checkpoint: 5da8e60]

## Verification Record
- Byte parity: all 6 skills in `.agents/skills/` and `internal/framework/templates/skills/`, both `workflow.md` copies, and both `COOPER.md` copies match Cooper `e2336f7bdd7a75ec15588bfb2f627ae198c11aeb` (`cmp`, 16 of 16 identical).
- `go test -race -cover ./...`: all packages pass (`internal/framework` 94.3%).
- `npm test`: 7 of 7 pass.
