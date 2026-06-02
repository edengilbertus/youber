# Product Definition: YOUBER (YouTube Live Stream Downloader)

## Initial Concept
YouTube Live Stream Downloader in Go (From Stream Start)

## Target Audience
- **Personal Archivers:** Individuals who want to save high-quality live streams for offline viewing and long-term storage.

## Core Value Proposition
YOUBER provides a reliable, high-performance way to archive YouTube live streams from their absolute beginning, bypassing common bot detection hurdles and ensuring the most robust output format for long-running recordings.

## Functional Requirements
- **Stream-Start Archiving:** Automatically seek and download from segment 0 (sq=0) regardless of when the tool starts during the live event.
- **Quality Selection:** Support for selecting specific resolutions and frame rates (e.g., 1080p60, 4K).
- **Scheduled Downloads:** Ability to provide a URL for a future event and have the tool wait for it to go live.
- **Waiting Mode:** Proactive polling for scheduled streams to ensure zero-second loss at the start.
- **Robust Muxing:** Produce MKV files to prevent file corruption in case of unexpected termination or crashes.

## Non-Functional Requirements
- **High Performance:** Utilize Go's concurrency model (goroutines) for parallel segment downloads to maximize available bandwidth.
- **Memory Efficiency:** Stream segments to disk as they arrive to maintain a low memory footprint even for multi-hour streams.
