# Implementation Plan: Implement Core Stream Resolution and Segment Fetching

## Phase 1: Project Initialization & Basic Client [checkpoint: cea5df7]
- [x] Task: Conductor - Setup Go project and modules (6b965b5)
    - [x] Initialize `go.mod`
    - [x] Create basic project structure
- [x] Task: Implement Innertube /player client (34499e3)
    - [x] **Write Tests:** Mock YouTube API responses for `TVHTML5` client.
    - [x] **Implement Feature:** Create a client that sends POST requests to `/youtubei/v1/player` with `TVHTML5` payload.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Project Initialization & Basic Client' (Protocol in workflow.md) (cea5df7)

## Phase 2: Manifest Parsing & Segment Resolution [checkpoint: d09dca4]
- [x] Task: Implement HLS/DASH manifest parser (22191ef)
    - [x] **Write Tests:** Parse sample manifests and verify segment URL extraction.
    - [x] **Implement Feature:** Logic to extract `BaseURL` and identify `sq=0`.
- [x] Task: Implement segment URL generator (3fde0a2)
    - [x] **Write Tests:** Verify incrementing segment sequence numbers.
    - [x] **Implement Feature:** Function to generate URLs for segments 0 to N.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Manifest Parsing & Segment Resolution' (Protocol in workflow.md) (d09dca4)

## Phase 3: Concurrent Downloader Core [checkpoint: 0890703]
- [x] Task: Implement segment downloader with worker pool (aaf44f8)
    - [x] **Write Tests:** Mock HTTP downloads and verify file creation.
    - [x] **Implement Feature:** Use goroutines and channels to manage parallel downloads.
- [x] Task: Implement progress tracking (7138aef)
    - [x] **Write Tests:** Verify progress updates are sent correctly.
    - [x] **Implement Feature:** Basic progress reporting (Charm.sh integration will come in a later track).
- [x] Task: Conductor - User Manual Verification 'Phase 3: Concurrent Downloader Core' (Protocol in workflow.md) (0890703)
