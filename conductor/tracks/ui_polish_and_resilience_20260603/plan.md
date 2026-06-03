# Implementation Plan: UI Polish and Resilience

## Phase 1: TUI Enhancements
- [x] Task: Add progress bars with speed & ETA 4faedd2
    - [ ] **Write Tests:** Add tests for progress bar formatting and rate calculation in `tui` package.
    - [ ] **Implement Feature:** Update `tui.Model` to track byte counts and calculate download speed and ETA based on `product-guidelines.md`.

## Phase 2: User Safety & Edge Cases
- [ ] Task: Implement `--force` flag and overwrite confirmation
    - [ ] **Write Tests:** Mock interactive terminal input to test overwrite prompt behavior in `Coordinator` or CLI entrypoint.
    - [ ] **Implement Feature:** Add `--force` flag to CLI options. If output file exists, prompt user unless `--force` is used.

## Phase 3: Code Quality & GoDoc
- [ ] Task: Ensure GoDoc on all public functions
    - [ ] **Write Tests:** N/A (Static analysis/linting task).
    - [ ] **Implement Feature:** Review all packages (`cli`, `client`, `downloader`, `manifest`, `muxer`, `tui`) and add compliant GoDoc comments to exported types and functions to meet the `workflow.md` quality gates.
