# Implementation Plan: FFmpeg Muxing Implementation

## Phase 1: FFmpeg Integration & Basic Muxing [checkpoint: c4f8c9f]
- [x] Task: Implement FFmpeg availability check (4c4ca27)
    - [x] **Write Tests:** Verify check returns error if ffmpeg is missing (mocked).
    - [x] **Implement Feature:** Function to check `exec.LookPath("ffmpeg")`.
- [x] Task: Implement segment concatenation wrapper (d2d22fb)
    - [x] **Write Tests:** Mock ffmpeg execution and verify command arguments.
    - [x] **Implement Feature:** Generate a concat list file and run `ffmpeg -f concat`.
- [x] Task: Conductor - User Manual Verification 'Phase 1: FFmpeg Integration & Basic Muxing' (Protocol in workflow.md) (c4f8c9f)

## Phase 2: Multi-Stream Muxing & Robustness [checkpoint: d68c41d]
- [x] Task: Implement audio/video merging (3b5f3ef)
    - [x] **Write Tests:** Verify arguments for merging separate tracks.
    - [x] **Implement Feature:** Logic to map separate audio and video inputs into one MKV.
- [x] Task: Implement muxing error handling & reporting (d22b369)
    - [x] **Write Tests:** Verify handling of non-zero FFmpeg exit codes.
    - [x] **Implement Feature:** Capture stderr from FFmpeg and report meaningful errors to the user.
- [x] Task: Conductor - User Manual Verification 'Phase 2: Multi-Stream Muxing & Robustness' (Protocol in workflow.md) (d68c41d)

## Phase: Review Fixes
- [x] Task: Apply review suggestions (53a5b99)
