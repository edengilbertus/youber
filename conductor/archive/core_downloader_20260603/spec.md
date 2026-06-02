# Specification: Implement Core Stream Resolution and Segment Fetching

## Overview
This track focuses on the foundational logic of YOUBER: resolving a YouTube URL into a streamable manifest, identifying the starting segment (sq=0), and downloading segments concurrently.

## User Stories
- As a user, I want to provide a YouTube URL and have the tool identify the live stream and its available formats.
- As a user, I want the tool to find the absolute beginning of the stream (segment 0) using the DVR window.
- As a user, I want to see a progress bar as segments are downloaded concurrently.

## Technical Details
- **Client Spoofing:** Implement Innertube /player API calls using the `TVHTML5` client to bypass PO token requirements for URLs.
- **Manifest Parsing:** Parse DASH/HLS manifests to extract the `BaseURL` and segment template, specifically identifying the `sq=0` starting point.
- **Worker Pool:** Implement a goroutine-based worker pool to download video and audio segments in parallel.
- **Local Storage:** Save segments as temporary files on disk before muxing.
- **Dependencies:** Use Go's `net/http` for network requests and `os` for file operations.

## Success Criteria
- [ ] Successfully retrieves a streamable manifest for a live YouTube video.
- [ ] Correct identifies the URL for segment 0.
- [ ] Downloads multiple segments concurrently and stores them correctly on disk.
- [ ] Passes all unit tests for manifest parsing and segment resolution.
