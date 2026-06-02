# Specification: FFmpeg Muxing Implementation

## Overview
This track implements the muxing stage of YOUBER. It involves using the FFmpeg command-line tool to merge downloaded video and audio segments into a single, robust MKV container.

## User Stories
- As a user, I want the separate video and audio streams to be merged automatically into a playable file.
- As a user, I want the output to be in MKV format to ensure file integrity even if the process is interrupted.

## Technical Details
- **FFmpeg Wrapper:** Create a Go module to execute FFmpeg as a subprocess.
- **Concat Demuxer:** Use FFmpeg's `concat` demuxer to merge segments efficiently without re-encoding when possible.
- **Stream Mapping:** Correct map video and audio streams into the final container.
- **Error Handling:** Detect if FFmpeg is missing from the system path and handle subprocess errors gracefully.
- **Cleanup:** (Optional/Shared) Logic to manage temporary segment files after successful muxing.

## Success Criteria
- [ ] Successfully merges a list of segments into a valid MKV file.
- [ ] Correct identifies and uses FFmpeg from the system path.
- [ ] Handles separate video-only and audio-only streams (DASH style).
- [ ] Passes integration tests using sample (dummy) media fragments.
