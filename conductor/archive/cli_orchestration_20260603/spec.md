# Specification: CLI Command Wiring & Orchestration

## Overview
This track integrates all previously built modules (Client, Manifest Poller, Downloader, Muxer, and TUI) into a cohesive executable using the `spf13/cobra` CLI framework. It will handle argument parsing, overall state orchestration, and graceful lifecycle management.

## User Stories
- As a user, I want to run `youber [url]` and have the entire download process start and run to completion.
- As a user, I want to specify an output file path using an `--output` or `-o` flag.
- As a user, I want to be able to hit `Ctrl+C` to cancel the download and have the tool clean up any temporary files.

## Technical Details
- **CLI Framework:** Use `github.com/spf13/cobra` to define the root command and flags.
- **Orchestrator:** Create a coordinator function that sequentially executes:
    1. FFmpeg availability check.
    2. URL parsing and Innertube client invocation.
    3. TUI initialization.
    4. Manifest polling and segment downloading (running concurrently with the TUI).
    5. Segment concatenation and stream muxing.
- **Lifecycle & Cleanup:** Manage context cancellation (`context.Context`) across all goroutines. Ensure temporary files (`os.MkdirTemp`) are removed reliably on success or failure.

## Success Criteria
- [ ] Cobra framework successfully parses a YouTube URL and optional flags.
- [ ] Running the binary starts the TUI and transitions through all states successfully.
- [ ] Complete video and audio are downloaded and muxed into the final MKV file.
- [ ] Interruption (Ctrl+C) cancels HTTP requests and removes temporary files.
