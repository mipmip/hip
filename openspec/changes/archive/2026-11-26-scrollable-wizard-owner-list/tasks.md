# Tasks

## 1. Window the owner step

- [x] 1.1 Add `ownerOffset` to `wizard` and a helper that returns the visible
  owner range from `window()` plus the fixed modal line count, and verify the
  boundary cases with unit tests (empty list, one row, list shorter than the
  body, list longer than the body).
- [x] 1.2 Render only the visible owner slice in `wizardView`, storing the
  returned offset, and verify with a test that 60 owners in a 20-line terminal
  show the first owner and never emit more than 20 lines.

## 2. Owner step keys

- [x] 2.1 Reset the owner offset when the provider step enters the owner step
  and keep the cursor clamped, verified by a test that starts at the owner step
  and moves past both ends.
- [x] 2.2 Handle `g`/`G`, `Ctrl+F`/`Ctrl+B` and `Ctrl+U`/`Ctrl+D` in the owner
  step using the same visible page size as the render, verified by tests for
  first, last, page and half-page movement.
- [x] 2.3 Keep the highlighted owner visible after any of those moves, verified
  by a test that asserts the cursor always lands inside the returned window.

## 3. Clamp modal frames

- [x] 3.1 Truncate a `centerBox` result to `m.height` lines when the height is
  known, and verify with a test that a body taller than the terminal yields
  exactly `m.height` lines with the top border intact.
- [x] 3.2 Count the owner step's error block in the fixed line count so the
  footer stays visible when `w.err` is set, verified by a test that renders the
  owner step with an error at a known height and finds the cancel hint.

## 4. Integration

- [x] 4.1 Add a view-level test that opens the wizard at the owner step with 60
  owners and a 51-line terminal, asserting the frame is 51 lines, the title is
  on line 1, and the first owner is visible.
- [x] 4.2 Manually open `hip tui --mode multiplex --flatlist --filter` in a
  tmux popup at 80% height, press `esc`, `n`, choose GitHub, and verify the
  first owner is visible and `G`/`g` reach both ends.

## Workflow follow-up

- Archive the change after the gate passes.
