# Specification: TUI Implementation (Charm.sh)

## Overview
This track implements the Terminal User Interface (TUI) for YOUBER using the Charm.sh ecosystem (Bubbletea, Bubbles, Lipgloss). The goal is to provide a rich, responsive, and modern terminal experience that displays download progress and application state clearly.

## User Stories
- As a user, I want to see a clear visual representation of my download progress (e.g., number of segments downloaded, ETA, speed).
- As a user, I want to see distinct status updates for different phases (e.g., "Resolving Stream...", "Downloading...", "Muxing...", "Complete").
- As a user, I expect the interface to be clean, modern, and uncluttered, showing only high-signal information.

## Technical Details
- **Framework:** Use `github.com/charmbracelet/bubbletea` for the application loop.
- **Components:** Use `github.com/charmbracelet/bubbles/progress` for the progress bar and `github.com/charmbracelet/bubbles/spinner` for indeterminate states (like muxing).
- **Styling:** Use `github.com/charmbracelet/lipgloss` for colors and layout formatting.
- **Integration:** Connect the TUI model to the `OnProgress` callbacks we established in the `downloader` package via Bubbletea `Cmd` messages.

## Success Criteria
- [ ] Displays an indeterminate spinner during the initial API resolution phase.
- [ ] Displays a functional progress bar that updates as segments are downloaded.
- [ ] Displays a clear status message indicating the current operation.
- [ ] Gracefully exits and leaves a clean terminal state upon completion or failure.
