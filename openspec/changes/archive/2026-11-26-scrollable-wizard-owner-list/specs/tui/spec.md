# Spec Delta

## ADDED Requirements

### Requirement: Scrollable wizard owner picker

The create-repository wizard's owner step SHALL window its choices to the height
available for the modal body and SHALL keep the highlighted owner visible while
the cursor moves. It SHALL support the same jump and paging keys as the main
lists: `g`/`G` for the first/last owner, `Ctrl+F`/`Ctrl+B` for a page, and
`Ctrl+U`/`Ctrl+D` for half a page.

#### Scenario: Long owner list starts at the first owner

- **WHEN** the wizard asks for an owner and the owner list is longer than the
  available rows
- **THEN** the frame fits the terminal height and the first owner is visible
  with the cursor on it

#### Scenario: Cursor movement scrolls the window

- **WHEN** the highlighted owner moves below the bottom of the visible window
- **THEN** the window scrolls so the highlighted owner stays visible

#### Scenario: Jump to the last owner

- **WHEN** the user presses `G` on a long owner list
- **THEN** the last owner is highlighted and visible

#### Scenario: Short owner list is unchanged

- **WHEN** every owner fits in the available rows
- **THEN** all owners are rendered with no scrolling

#### Scenario: Unknown height renders every owner

- **WHEN** the terminal height is not yet known
- **THEN** all owners are rendered as before

### Requirement: Modal content never exceeds a known terminal height

When the terminal height is known, the TUI SHALL keep every modal frame within
that height. Content taller than the available space SHALL be windowed instead
of being emitted as a frame that the renderer clips from the top.

#### Scenario: Tall wizard in a tmux popup

- **WHEN** the create-repository wizard shows an owner list taller than the
  popup in which the TUI runs
- **THEN** the rendered frame is no taller than the terminal height and the
  modal title and first rows remain on screen
