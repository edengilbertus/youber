# Specification: Scheduled Downloads & Waiting Mode

## Overview
This track implements a "Waiting Mode" that allows the CLI to accept URLs for scheduled YouTube live streams. The tool will proactively poll the YouTube API until the stream goes live, ensuring the download starts from the very beginning without manual intervention.

## User Stories
- As a user, I want to provide a URL for an upcoming stream and have the tool wait automatically.
- As a user, I want to see a countdown timer or status updates while waiting so I know the tool is working.
- As a user, I expect the tool to stop waiting if the scheduled stream is officially cancelled by the creator.

## Functional Requirements
- **Polling Strategy:** Implement a moderate polling interval (e.g., every 30-60 seconds) to balance responsiveness with API limits.
- **User Feedback:** Provide clear console output, including periodic logs, a countdown timer (if the scheduled time is available), and lay the groundwork for a TUI "Waiting" state.
- **Cancellation Detection:** The polling loop must exit gracefully if the `playabilityStatus` indicates the event has been cancelled or made private.
- **Resilience:** The waiting loop must automatically retry on transient network errors instead of failing immediately.

## Technical Details
- **Innertube Client (`internal/client`):** Update the `PlayerResponse` structs to parse the scheduled start time and waiting status from the `playabilityStatus` or `videoDetails` fields.
- **Coordinator (`internal/cli/coordinator.go`):** Introduce a blocking wait loop that queries the `PlayerClient` at the defined interval until a valid HLS manifest URL is returned or a terminal error occurs.
- **Context Management:** Ensure `signal.NotifyContext` correctly cancels the waiting loop if the user presses Ctrl+C.

## Success Criteria
- [ ] Tool correctly identifies a scheduled stream URL and enters waiting mode.
- [ ] Tool successfully transitions from waiting to downloading once the stream goes live.
- [ ] Tool handles transient network errors during the wait phase without crashing.
- [ ] Tool exits with a clear error message if the scheduled stream is cancelled.
