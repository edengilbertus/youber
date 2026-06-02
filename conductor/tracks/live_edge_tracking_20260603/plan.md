# Implementation Plan: Live Edge Tracking & Finalization

## Phase 1: Polling Logic & State Management [checkpoint: be4e807]
- [x] Task: Implement manifest poller (379196b)
    - [x] **Write Tests:** Mock periodic manifest updates and verify segment discovery.
    - [x] **Implement Feature:** Create a poller that fetches the manifest at a configured interval.
- [x] Task: Implement segment tracking state (379196b)
    - [x] **Write Tests:** Verify deduplication of already seen/downloaded segments.
    - [x] **Implement Feature:** Maintain a set or map of segment IDs to ensure no duplicate downloads.
- [x] Task: Conductor - User Manual Verification 'Phase 1: Polling Logic & State Management' (Protocol in workflow.md) (be4e807)

## Phase 2: End-of-Stream & Coordination
- [x] Task: Implement end-of-stream detection (27d852f)
    - [x] **Write Tests:** Parse a manifest with `#EXT-X-ENDLIST` and verify signal is sent.
    - [x] **Implement Feature:** Extend the HLS parser to detect the end-of-stream tag.
- [x] Task: Integrate Poller with Downloader (5a2da0c)
    - [x] **Write Tests:** Verify downloader waits for new segments from the poller.
    - [x] **Implement Feature:** Connect the poller to the downloader's worker pool using channels.
- [x] Task: Conductor - User Manual Verification 'Phase 2: End-of-Stream & Coordination' (Protocol in workflow.md) (1c9368c)
