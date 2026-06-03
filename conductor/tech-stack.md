# Tech Stack: YOUBER

## Core Technologies
- **Go (Golang) 1.22+:** The primary language for building the downloader, selected for its excellent concurrency primitives and networking performance.
- **FFmpeg:** External binary dependency required for muxing separate audio and video DASH/HLS segments into the final output file (MKV).

## Libraries & Frameworks
- **Charm.sh (Bubbletea / Bubbles):** Used for building the terminal user interface (TUI), specifically for rich progress bars and responsive status updates.
- **spf13/cobra:** The industry-standard CLI framework for Go, used for command wiring, flag parsing, and orchestration.
- **Standard Library (`net/http`, `os`, `io`, etc.):** Leveraged extensively for segment fetching, file management, and concurrency.

## Infrastructure & Tools
- **Go Modules:** For dependency management.
- **Go Testing (Standard Library):** For unit and integration testing.

## Integration Points
- **YouTube Innertube API:** Accessed via direct HTTP requests spoofing various clients (TVHTML5, iOS, Android) to retrieve stream manifests.
- **HLS/DASH Manifests:** Parsed to identify segment sequences (sq=0).
