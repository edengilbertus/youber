# Specification: Live Edge Tracking & Finalization

## Overview
This track implements the logic to keep the downloader synchronized with the live stream's edge. It ensures that the tool continues to fetch new segments as they are published and gracefully shuts down when the stream ends.

## User Stories
- As a user, I want the tool to continue downloading as long as the stream is live.
- As a user, I want the tool to automatically stop and finalize the download when the stream finishes.

## Technical Details
- **Polling Loop:** Implement a periodic manifest fetch (e.g., every 2-5 seconds).
- **Segment Discovery:** Compare newly fetched manifests with the previous state to identify new segment sequence numbers.
- **End-of-Stream Detection:** Detect the `#EXT-X-ENDLIST` tag in HLS manifests.
- **Concurrency:** Ensure the poller coordinates correctly with the downloader's worker pool (e.g., via a shared channel or state).
- **Graceful Termination:** Signal the downloader to stop once all segments up to the end-list have been processed.

## Success Criteria
- [ ] Correct identifies new segments in a polling cycle.
- [ ] Detects the end-of-stream signal and triggers the finalization sequence.
- [ ] Handles cases where the downloader is faster than the live stream (waits for new segments).
- [ ] Passes integration tests for the polling/downloading lifecycle.
