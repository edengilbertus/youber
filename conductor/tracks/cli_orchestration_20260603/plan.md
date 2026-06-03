# Implementation Plan: CLI Command Wiring & Orchestration

## Phase 1: CLI Framework Setup & Flag Parsing [checkpoint: 176987f]
- [x] Task: Conductor - Add Cobra dependencies dc2853b
    - [ ] Run `go get github.com/spf13/cobra`
- [x] Task: Implement Root Command ea7189a
    - [ ] **Write Tests:** Verify flags (e.g. `--output`) and positional args (URL) are parsed correctly.
    - [ ] **Implement Feature:** Create the root `cobra.Command` in `cmd/root.go` and wire it to `main.go`.
- [x] Task: Conductor - User Manual Verification 'Phase 1: CLI Framework Setup & Flag Parsing' (Protocol in workflow.md) 176987f

## Phase 2: Orchestration & Cleanup [checkpoint: 23b748f]
- [x] Task: Implement lifecycle coordinator b8c6e84
    - [ ] **Write Tests:** Verify coordinator creates temp dirs, runs steps, and cleans up on exit/error.
    - [ ] **Implement Feature:** Write an orchestrator that drives the Downloader, Poller, Muxer, and TUI in sequence.
- [x] Task: Implement graceful cancellation (Ctrl+C) c9bd076
    - [ ] **Write Tests:** Verify context cancellation propagates to HTTP clients and goroutines.
    - [ ] **Implement Feature:** Use `signal.NotifyContext` to trigger cleanup and UI exit when interrupted.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Orchestration & Cleanup' (Protocol in workflow.md) 23b748f

## Phase: Review Fixes
- [x] Task: Apply review suggestions 37ffadc
