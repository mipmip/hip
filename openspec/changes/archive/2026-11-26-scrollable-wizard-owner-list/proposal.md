# Proposal

## Why

The create-repository wizard renders every owner in the owner step without a
viewport. With more owners than the terminal height, the centered box grows
taller than the screen. The renderer then keeps only the bottom lines, dropping
the box header and the first owners. The cursor starts on the first owner, in
that dropped band, so the first choices cannot be seen or reached. This shows up
in the `prefix + G` tmux popup (`-h 80%`), where a 60-owner list loses its top
and the first visible row is `linden-project`.

## What Changes

- Window the wizard's owner picker to the height available for the modal body,
  with a scroll offset that follows the highlighted owner.
- Add paging and jump keys to the owner step (`g`/`G`, `Ctrl+F`/`Ctrl+B`,
  `Ctrl+U`/`Ctrl+D`) matching the main lists.
- Keep the modal frame within the terminal height when the height is known, so
  an oversized list can no longer be clipped from the top by the renderer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `tui`: the wizard owner picker must window its choices and keep the
  highlighted choice visible on any terminal height; a modal frame must not
  exceed the known terminal height.

## Impact

- `internal/tui/wizard.go`: owner step rendering, cursor movement keys, and
  owner-step scroll state.
- `internal/tui/collections.go`: `centerBox` currently pads a short box but
  leaves a tall box unclipped.
- `internal/tui/wizard_test.go` and viewport helpers: tests for long owner
  lists, offset tracking, and a frame that fits a known height.
