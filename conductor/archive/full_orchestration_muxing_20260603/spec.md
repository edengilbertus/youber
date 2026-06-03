# Specification: Full Orchestration & Muxing

## Overview
This track completes the download lifecycle by ensuring the Coordinator waits for the download to finish, triggers the final FFmpeg muxing process to produce an MKV file, and handles the temporary workspace appropriately.

## User Stories
- As a user, I want the tool to automatically combine the downloaded segments into a single, playable video file once the stream ends or I stop it.
- As a user, if the muxing process fails, I want the downloaded segments to be preserved so I can attempt manual recovery.
- As a user, I want temporary files stored in the current working directory to avoid filling up my system's temporary partition with large video files.

## Functional Requirements
- **Completion Trigger:** The muxing phase must begin either when the stream naturally ends (Poller detects EOF) or when the user safely interrupts the process (Ctrl+C).
- **Muxing Execution:** Use `muxer.ConcatSegments` (and `muxer.MergeStreams` if applicable) to produce the final output file.
- **Workspace Management:**
  - Create the temporary workspace (e.g., `youber-tmp-*`) in the current working directory.
  - Delete the temporary workspace ONLY if the final muxing is successful. If muxing fails, leave the files intact and notify the user of their location.

## Technical Details
- **Coordinator Updates:** Modify `internal/cli/coordinator.go` to block and wait for a signal indicating the download phase is complete (either via Context cancellation or a channel from the Poller/Downloader).
- **Cleanup Logic:** Refactor the `cleanup` method to be conditionally called based on the success of the `Coordinate` function.

## Success Criteria
- [ ] Tool correctly waits for the stream to finish before exiting.
- [ ] Tool successfully produces a playable MKV file upon completion or safe interrupt.
- [ ] Temporary files are created in the current directory.
- [ ] Temporary files are automatically deleted on success, but preserved on muxing failure.