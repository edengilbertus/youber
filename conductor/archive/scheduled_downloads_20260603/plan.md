# Implementation Plan: Scheduled Downloads & Waiting Mode

## Phase 1: Scheduled Stream Detection [checkpoint: 484587f]
- [x] Task: Update PlayerResponse to parse scheduled status and time 888c37d
    - [ ] **Write Tests:** Provide a mock JSON for a scheduled stream and verify the status and scheduled start time are extracted correctly.
    - [ ] **Implement Feature:** Update `internal/client/player.go` to capture `status`, `reason`, and relevant time fields from `playabilityStatus`.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Scheduled Stream Detection' (Protocol in workflow.md) 484587f

## Phase 2: Waiting Loop & Orchestration [checkpoint: 2199959]
- [x] Task: Implement polling wait loop in Coordinator 125d6fb
    - [ ] **Write Tests:** Mock a sequence of client responses: 'scheduled' -> 'scheduled' -> 'live' and verify the coordinator waits and then proceeds.
    - [ ] **Implement Feature:** Add logic in `internal/cli/coordinator.go` to loop with a 30-second delay if the stream is scheduled, printing countdown logs.
- [x] Task: Implement error resilience and cancellation 6f963d5
    - [ ] **Write Tests:** Mock transient network errors and verify retry logic. Mock a 'cancelled' status and verify graceful exit.
    - [ ] **Implement Feature:** Add retry backoff for network errors and check for terminal statuses in the polling loop.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Waiting Loop & Orchestration' (Protocol in workflow.md) 2199959

## Phase: Review Fixes
- [x] Task: Apply review suggestions 427253d
