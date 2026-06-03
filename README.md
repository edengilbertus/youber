# 📺 youber

A fast, resilient YouTube live stream archiver and VOD downloader written in Go.

**youber** captures YouTube live streams in real-time (or downloads finished VODs) and produces a single muxed `.mkv` file — no browser required.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?style=flat)
![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux%20%7C%20Windows-blue?style=flat)

---

## ✨ Features

- **Live Stream Archiving** — Captures live streams in real-time as they happen
- **VOD Downloads** — Downloads finished videos with automatic resume on connection drops
- **DASH + HLS Support** — Handles both adaptive DASH and HLS manifest formats
- **Automatic Muxing** — Merges separate video/audio tracks into a single `.mkv` via FFmpeg
- **Smart Client Spoofing** — Falls back through multiple YouTube client fingerprints (Android → iOS → TV) to bypass login walls
- **CDN-Resilient** — Transport-level timeouts, exponential backoff, and connection resume to handle Google CDN throttling
- **Beautiful TUI** — Bubble Tea-powered terminal UI with real-time progress

## 📋 Prerequisites

- **Go 1.22+** — [install](https://go.dev/dl/)
- **FFmpeg** — Required for muxing

  ```bash
  # macOS
  brew install ffmpeg

  # Ubuntu/Debian
  sudo apt install ffmpeg

  # Windows (scoop)
  scoop install ffmpeg
  ```

## 🚀 Installation

```bash
# Clone and build
git clone https://github.com/edengilbert/youber.git
cd youber
go build -o youber .

# Optional: install globally
sudo cp youber /usr/local/bin/
```

## 📖 Usage

### Interactive Mode

```bash
youber
# Enter YouTube Live Stream URL: https://www.youtube.com/watch?v=...
# Enter preferred quality (e.g. 1080p, 720p) [default: highest]:
```

### Command Line

```bash
# Download with default settings
youber https://www.youtube.com/watch?v=VIDEO_ID

# Specify output file and quality
youber -o stream.mkv -q 1080p https://www.youtube.com/watch?v=VIDEO_ID

# Force overwrite existing file
youber -f -o output.mkv https://www.youtube.com/watch?v=VIDEO_ID
```

### Flags

| Flag | Description |
|------|-------------|
| `-o, --output` | Output file path (default: auto-generated from title) |
| `-q, --quality` | Preferred quality (e.g., `1080p`, `720p`); falls back to highest |
| `-f, --force` | Force overwrite if output file exists |
| `-h, --help` | Show help |

## 🏗️ Architecture

```
youber/
├── main.go                    # Entry point
├── cmd/                       # CLI command setup (Cobra)
├── internal/
│   ├── cli/
│   │   └── coordinator.go     # Orchestrates the full download pipeline
│   ├── client/
│   │   ├── player.go          # YouTube InnerTube API client
│   │   └── dash_client.go     # DASH format selection
│   ├── downloader/
│   │   └── downloader.go      # Concurrent segment downloader
│   ├── manifest/
│   │   ├── dash.go            # DASH manifest polling
│   │   ├── poller.go          # HLS manifest polling
│   │   └── resolver.go        # Segment URL resolution
│   ├── muxer/
│   │   └── ffmpeg.go          # FFmpeg muxing (concat, merge, DASH-to-HLS)
│   └── tui/
│       └── model.go           # Bubble Tea terminal UI
└── conductor/                 # Multi-stream orchestration
```

## 🔧 How It Works

1. **API Call** — Queries YouTube's InnerTube API to get stream metadata and manifest URLs
2. **Manifest Polling** — Polls the HLS/DASH manifest every 2 seconds for new segments
3. **Concurrent Download** — 4 worker goroutines fetch video segments (+ 4 for audio in DASH mode)
4. **Gap Handling** — Missing segments are marked with `#EXT-X-GAP` in the HLS playlist
5. **Muxing** — FFmpeg concatenates segments and merges video/audio into a final `.mkv`

### CDN Resilience

YouTube's CDN is aggressive about throttling and blocking automated downloads. youber handles this with:

- **Transport-level timeouts** — 5s TCP connect, 5s TLS handshake, 10s response headers (catches stalled connections fast without killing slow transfers)
- **Per-request context timeouts** — 30s for live segments, unlimited for VOD streams
- **Exponential backoff** — 1s → 2s → 4s → 8s between retries
- **URL signature preservation** — String manipulation instead of `url.Parse/Encode` to avoid breaking YouTube's cryptographic URL signatures
- **Single-stream VOD downloads** — Downloads VODs as one continuous GET request (how YouTube expects real clients to behave) with automatic resume on connection drops

## 📄 License

MIT — see [LICENSE](LICENSE)

## ⚠️ Disclaimer

This tool is for **personal archival use only**. Respect YouTube's Terms of Service and the content creators' rights. Do not use this tool to redistribute copyrighted content.
