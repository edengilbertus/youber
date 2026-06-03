# Specification: Quality Selection

## Overview
This track enables users to choose their preferred video resolution and frame rate when downloading a YouTube live stream. It involves updating the Innertube client to handle format filtering and the CLI to expose these options.

## User Stories
- As a user, I want to see a list of available qualities for a stream.
- As a user, I want to specify a quality (e.g., 1080p, 720p) via a CLI flag.
- As a user, I expect the tool to default to the highest available quality if none is specified.

## Technical Details
- **Innertube Client:** Update `internal/client/player.go` to parse the `adaptiveFormats` or `formats` fields from the player response.
- **Filtering Logic:** Implement a utility to filter and sort formats by resolution and bitrate.
- **CLI Flags:** Add a `--quality` or `-q` flag to the root command using Cobra.
- **TUI Integration:** (Optional/Future) Display available qualities in the UI if needed, but primarily focus on CLI flag support first.

## Success Criteria
- [ ] Tool correctly identifies and lists available resolutions for a given URL.
- [ ] Specifying `--quality 720p` downloads the 720p stream instead of the default.
- [ ] Handles cases where the requested quality is not available (e.g., falls back or errors with a helpful message).
