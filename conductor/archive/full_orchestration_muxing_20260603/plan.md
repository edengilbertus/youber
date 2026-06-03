# Implementation Plan: Full Orchestration & Muxing

## Phase 1: Workspace Management Updates [checkpoint: d4cd21f]
- [x] Task: Update workspace creation and cleanup logic f7cb7d7
    - [ ] **Write Tests:** Verify temp dir is created in the current directory and cleanup is conditional based on success flags.
    - [ ] **Implement Feature:** Modify `setupWorkspace` to use `./youber-tmp-*` and update `Coordinate` to only `cleanup` if no muxing error occurred.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Workspace Management Updates' (Protocol in workflow.md) d4cd21f

## Phase 2: Download Synchronization [checkpoint: 97a130b]
- [x] Task: Synchronize Coordinator with Poller and Context 56497c0
    - [ ] **Write Tests:** Mock EOF and Context Cancellation, verifying the coordinator waits and then proceeds to the next steps.
    - [ ] **Implement Feature:** Update `Coordinate` to wait for a signal from the Poller (indicating stream end) or `ctx.Done()`.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Download Synchronization' (Protocol in workflow.md) 97a130b

## Phase 3: Final Muxing Execution [checkpoint: 0d0a5d2]
- [x] Task: Trigger FFmpeg muxing upon completion 3c47c0d
    - [ ] **Write Tests:** Mock `muxer.ConcatSegments` to verify it is called with the correct list of files after synchronization.
    - [ ] **Implement Feature:** Add a call to `muxer.ConcatSegments` in `Coordinate` after the download wait block, passing the collected segment list.
- [x] Task: Conductor - User Manual Verification 'Phase 3: Final Muxing Execution' (Protocol in workflow.md) 0d0a5d2