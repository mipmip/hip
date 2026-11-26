---
# skull2-7io6
title: top items in long list are invisble, pager?
status: completed
type: bug
priority: normal
created_at: 2026-11-26T17:20:17Z
updated_at: 2026-11-26T22:50:43Z
---

OpenSpec change: scrollable-wizard-owner-list

## Summary of Changes

The create-repository wizard rendered every owner into a centered box, so a long
owner list produced a frame taller than the terminal. The renderer kept only the
bottom lines, which hid the first owners and left the cursor on an off-screen row.

The owner step now windows its list with the same scroll margin as the main
lists, keeps the highlighted owner visible, and supports `g`/`G`,
`Ctrl+F`/`Ctrl+B` and `Ctrl+U`/`Ctrl+D`. Modal frames are clamped to a known
terminal height as a safety net.

Verified with unit and view tests (60 owners at 20 and 51 lines, paging, unknown
height, error state) and a manual run in a 20-row tmux pane. Shipped in commit
c1b7abaf; OpenSpec change archived as 2026-11-26-scrollable-wizard-owner-list.
