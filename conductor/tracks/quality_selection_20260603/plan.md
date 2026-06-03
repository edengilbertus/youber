# Implementation Plan: Quality Selection

## Phase 1: Format Parsing & Selection Logic [checkpoint: ee802c1]
- [x] Task: Update PlayerResponse to include formats 68fa696
    - [ ] **Write Tests:** Verify parsing of `adaptiveFormats` from a sample JSON.
    - [ ] **Implement Feature:** Update `internal/client/player.go` with necessary structs.
- [x] Task: Implement format selection utility 1689d14
    - [ ] **Write Tests:** Verify selecting best format or specific resolution from a list.
    - [ ] **Implement Feature:** Create `internal/client/formats.go` with selection logic.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Format Parsing & Selection Logic' (Protocol in workflow.md) ee802c1

## Phase 2: CLI Integration [checkpoint: abdc53f]
- [x] Task: Add quality flag to root command a34b2ce
    - [ ] **Write Tests:** Verify `--quality` flag is parsed correctly.
    - [ ] **Implement Feature:** Update `cmd/root.go` to include the flag and pass it to the coordinator.
- [x] Task: Update Coordinator to use selected quality fa799fa
    - [ ] **Write Tests:** Verify coordinator passes quality preference to the client.
    - [ ] **Implement Feature:** Update `internal/cli/coordinator.go` to filter formats based on the flag.
- [x] Task: Conductor - User Manual Verification 'Phase 2: CLI Integration' (Protocol in workflow.md) abdc53f

## Phase: Review Fixes
- [x] Task: Apply review suggestions 138ac07
