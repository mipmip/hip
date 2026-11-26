# Design

## Context

See `proposal.md` for the problem. The affected code is the modal layer of the
TUI: `wizardView` in `internal/tui/wizard.go` and `centerBox` in
`internal/tui/collections.go`.

The main lists already have a hand-rolled windowing function in
`internal/tui/viewport.go`:

```go
window(cursor, offset, height, chrome, n) (first, last int)
```

It applies a 2-row scroll margin, clamps the offset to the list, and treats
`height <= 0` as "render everything". The wizard does not use it and has no
offset of its own. Its owner step joins every owner into one body string, and
`centerBox` wraps that in a border plus padding and calls
`lipgloss.Place(width, height, ...)`. Place pads a short box but does not shrink
a tall one, so a 69-line box in a 51-line popup is emitted whole. Bubble Tea
keeps the last 51 lines, dropping the top.

## Goals / Non-Goals

**Goals:**

- The owner step scrolls with the highlighted owner, using the same margin
  behavior as the main lists.
- The rendered modal never exceeds a known terminal height.
- The paging and jump keys behave the same as in the main lists.

**Non-Goals:**

- Changing how the wizard chooses owners, or the owner list's contents.
- Reworking other modal steps. They have a bounded number of choices.
- Handling unknown height differently; it keeps the render-everything path.

## Decisions

### Reuse `window()` with a wizard-local offset

Add `ownerOffset int` to `wizard` and call `window(w.ownerCursor, w.ownerOffset,
bodyHeight, bodyChrome, len(w.owners))`, then store the returned offset back.
Keeping a separate offset avoids sharing navigation state with the list view and
avoids coupling the wizard to `m.offset`.

Alternative: call `m.applyWindow(n)`. Rejected because it writes `m.offset` and
computes chrome for the main lists, which the modal does not have.

Alternative: use `bubbles/viewport`. Rejected because it adds a second scrolling
implementation for one modal and does not fit the row-cursor model.

### Count the modal's fixed lines to derive the body height

The box consumes a top and bottom border plus one padding row each, and the body
has a fixed title, blank, "Owner" heading, blank, and footer line. The owner rows
are the only variable part, so:

```text
visible = m.height - (border 2 + padding 2 + fixed body lines 4 + footer 1)
```

When that is less than 1, clamp to 1 and let the frame be as small as the
terminal allows, matching `window()`'s behavior in tiny panes.

Alternative: clamp in `centerBox` only. Rejected because it can keep the top of
the box while leaving later owners unreachable, and it would hide the footer
instead of the rows.

### Reset the offset when the step is entered

Set `ownerOffset = 0` when the provider step moves to the owner step, alongside
the existing `ownerCursor = 0`. The list is fixed for that step, so no other
reset is needed.

### Add keys in the owner step only

`g`/`G`, `Ctrl+F`/`Ctrl+B`, and `Ctrl+U`/`Ctrl+D` are handled in the
`wizardOwner` case. Page size comes from the same visible count as the render.
No global key map changes are needed, so the text-entry steps keep every
character.

### Defensive clamp in `centerBox`

After rendering the box, if `m.height > 0` and the box is taller, truncate it to
`m.height` lines from the top before `lipgloss.Place`. This is a safety net for
modals that are not windowed, such as the review step with a long error message.
The owner step no longer relies on it.

## Risks / Trade-offs

- [Chrome count drifts if the owner step gains a line] → derive the visible count
  in one helper used by both rendering and key handling, and assert frame height
  in a test with a known height.
- [Error text adds lines below the footer] → the error block is counted in the
  body chrome for the owner step, and the `centerBox` clamp catches what is left.
- [Offset survives a background refresh that changes the owner list] → the owner
  list is snapshotted when the wizard opens; a refresh does not touch it.
- [Tiny terminal leaves one row for owners] → same constraint as the main list;
  the frame stays within the height rather than losing its top.
