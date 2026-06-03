# Implementation Plan: TUI Implementation (Charm.sh)

## Phase 1: Core TUI Framework & Styling [checkpoint: ce66ba7]
- [x] Task: Conductor - Add Charm.sh dependencies (ef062f2)
    - [x] Run `go get github.com/charmbracelet/bubbletea github.com/charmbracelet/bubbles github.com/charmbracelet/lipgloss`
- [x] Task: Implement basic Bubbletea model and styles (856b1c9)
    - [x] **Write Tests:** Create simple assertions for state transitions (e.g., Init -> Downloading).
    - [x] **Implement Feature:** Define the `Model` struct, `Init`, `Update`, and `View` methods with basic Lipgloss styling.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Core TUI Framework & Styling' (Protocol in workflow.md) (ce66ba7)

## Phase 2: Progress & State Integration [checkpoint: 4076883]
- [x] Task: Integrate progress bar and spinner components (c180cb3)
    - [x] **Write Tests:** Test formatting functions for progress text.
    - [x] **Implement Feature:** Add `progress.Model` and `spinner.Model` to the main TUI model.
- [x] Task: Wire downloader events to TUI messages (664b0cb)
    - [x] **Write Tests:** Ensure progress messages trigger model updates.
    - [x] **Implement Feature:** Create a bridge between the downloader's `OnProgress` callback and Bubbletea's message loop (`tea.Send`).
- [x] Task: Conductor - User Manual Verification 'Phase 2: Progress & State Integration' (Protocol in workflow.md) (4076883)

## Phase: Review Fixes
- [x] Task: Apply review suggestions (fb60135)
