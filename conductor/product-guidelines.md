# Product Guidelines: YOUBER

## Core Design Principles
- **Efficiency First:** The CLI should be responsive and provide immediate feedback.
- **Robustness:** Prioritize successful completion and data integrity over fancy features.
- **Transparency:** Provide technical details when things go wrong to empower users to troubleshoot.

## User Interface (CLI)
- **Modern Clean Aesthetic:** Use clear typography and consistent spacing in the terminal.
- **Feedback Loop:**
    - Provide **Visual Progress Bars** for active downloads, showing speed, ETA, and segment progress.
    - Use **Minimalist Status** lines for secondary tasks (e.g., "Muxing video...", "Cleaning up...").
    - Avoid excessive clutter; only show high-signal information by default.

## Prose and Communication
- **Tone:** Professional, direct, and approachable.
- **Error Messages:**
    - Must be **Detailed & Technical**.
    - Include the specific failure point (e.g., "HTTP 403 on segment 452") and suggested remediation if known (e.g., "Check network connection or PO token status").

## UX Patterns
- **Safety Guards:** Confirm before overwriting existing files unless a force flag is used.
- **Graceful Exit:** Ensure temporary segments are cleaned up on failure or manual cancellation, but allow for resumption if possible.
