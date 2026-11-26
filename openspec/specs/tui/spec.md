# tui Specification

## Purpose
TBD - created by archiving change add-tui. Update Purpose after archive.

## Requirements

### Requirement: Hierarchic browsing

The system SHALL let the user navigate provider → owner → repositories, reading
from the cache.

#### Scenario: Drill down and back

- **WHEN** the user selects a provider then an owner
- **THEN** the repositories for that owner are shown, and the user can navigate
  back up the hierarchy

### Requirement: Fuzzy filter

The system SHALL provide a global filter across repositories that parses the
query as an fzf-style extended-search expression: whitespace-separated AND
terms, each term optionally negated (`!`) and optionally anchored as a prefix
(`^`), suffix (`$`), or exact-substring/fuzzy toggle (`'`). Within an AND group,
terms separated by `|` form an OR sub-group (`a b | c` means `a AND (b OR c)`).
A bare term (no operator) is matched according to the configured
`search_strategy`: subsequence when `fuzzy`, case-insensitive substring when
`substring`. The `'` prefix toggles a term to the opposite of the configured
strategy. All matching is case-insensitive. An empty query matches everything.

The extended matcher SHALL apply uniformly at every navigation level (providers,
owners, repos) and in the flat all-repositories view, replacing the previous
subsequence-only behavior.

#### Scenario: Filter narrows the list

- **WHEN** the user activates the filter and types a query
- **THEN** the visible repositories are limited to matches of the parsed query

#### Scenario: Bare term follows the configured strategy

- **WHEN** `search_strategy` is `substring` and the user types `nivis`
- **THEN** only repositories whose matched string contains the literal substring
  `nivis` (case-insensitive) are shown, excluding mere subsequence matches

#### Scenario: Quote toggles to the opposite strategy

- **WHEN** `search_strategy` is `fuzzy` and the user types `'nivis`
- **THEN** only literal-substring matches of `nivis` are shown; and **WHEN**
  `search_strategy` is `substring` and the user types `'nvs`, subsequence
  matches of `nvs` are shown

#### Scenario: Prefix and suffix anchors

- **WHEN** the user types `^foo`
- **THEN** only matched strings that start with `foo` are shown; and **WHEN** the
  user types `bar$`, only matched strings that end with `bar` are shown

#### Scenario: Negation excludes matches

- **WHEN** the user types `!archived`
- **THEN** repositories whose matched string matches `archived` are excluded from
  the visible list

#### Scenario: Multiple terms AND together

- **WHEN** the user types `foo bar`
- **THEN** only repositories matching both `foo` and `bar` are shown

#### Scenario: OR within an AND group

- **WHEN** the user types `foo bar | baz`
- **THEN** only repositories matching `foo` AND (`bar` OR `baz`) are shown

### Requirement: Clone from the TUI

The system SHALL clone the selected repository, or all multi-selected
repositories, to their templated target paths.

#### Scenario: Single clone

- **WHEN** the user selects a repository and triggers clone
- **THEN** it is cloned to its resolved target and the row shows a cloned status

#### Scenario: Bulk clone

- **WHEN** the user multi-selects repositories and triggers clone
- **THEN** each is cloned and progress is shown

### Requirement: Open in browser and refresh

The system SHALL open a repository's web URL and refresh the current provider's
cache on demand.

#### Scenario: Open in browser

- **WHEN** the user triggers open on a repository
- **THEN** its `web_url` is opened in the default browser

#### Scenario: Refresh

- **WHEN** the user triggers refresh
- **THEN** the current provider's cache is re-fetched and the list updates

### Requirement: Scrolling viewport for long lists

The TUI SHALL render only the rows that fit in the available terminal height and
SHALL scroll the visible window to keep the highlighted row visible, for every
list level (providers, owners, repositories).

#### Scenario: Cursor stays visible when moving past the bottom

- **WHEN** the list is longer than the visible area and the user moves the
  cursor below the currently visible rows
- **THEN** the window scrolls so the highlighted row remains visible

#### Scenario: Cursor stays visible when moving past the top

- **WHEN** the user moves the cursor above the currently visible rows
- **THEN** the window scrolls up so the highlighted row remains visible

#### Scenario: Unknown terminal height renders all rows

- **WHEN** the terminal height is unknown (not yet reported, `height <= 0`)
- **THEN** all rows are rendered without windowing

#### Scenario: Window resets when the scope changes

- **WHEN** the user drills into or back out of a level, edits the filter, or
  refreshes
- **THEN** the scroll window resets to the top with the cursor on the first row

### Requirement: Scroll-off margin

The TUI SHALL keep a fixed margin of 2 rows between the highlighted row and the
top/bottom edge of the visible window, collapsing the margin at the start and
end of the list.

#### Scenario: Window scrolls before the cursor reaches the edge

- **WHEN** the highlighted row moves within 2 rows of the bottom of the visible
  window and more rows exist below
- **THEN** the window scrolls to preserve the 2-row margin

#### Scenario: Margin collapses at list ends

- **WHEN** the highlighted row is at or near the first or last row of the list
- **THEN** the window shows the list end without a phantom blank margin

#### Scenario: Margin is capped for small terminals

- **WHEN** the visible area is too short to hold the full margin on both sides
- **THEN** the margin is reduced so at least the highlighted row is shown

### Requirement: Paging and jump keys

The TUI SHALL provide keys to move by a screen, half a screen, and to the first
or last row, in addition to single-row movement. In the main navigation lists,
`g` and `G` SHALL jump to the first and last row, and `Ctrl+F` and `Ctrl+B`
SHALL page down and up. In the detail pane, `g`, `G`, `Home`, and `End` SHALL
jump, and `Ctrl+F` and `Ctrl+B` SHALL page down and up as aliases for `f` and
`b`. While filtering, `g` and `G` SHALL remain query characters.

#### Scenario: Page down and page up

- **WHEN** the user presses `PgDn`, `PgUp`, `Ctrl+F`, or `Ctrl+B` in a main
  navigation list
- **THEN** the cursor moves down or up by roughly one visible screen and the
  window follows

#### Scenario: Half-page down and up

- **WHEN** the user presses `Ctrl-D` or `Ctrl-U`
- **THEN** the cursor moves down or up by roughly half a visible screen

#### Scenario: Jump to first and last

- **WHEN** the user presses `g`, `G`, `Home`, or `End` in a main navigation list
- **THEN** the cursor jumps to the first or last row and the window follows

#### Scenario: Detail pane jumps and pages

- **WHEN** the user presses `g`, `G`, `Home`, or `End` in the detail pane
- **THEN** the README scrolls to the first or last line
- **WHEN** the user presses `Ctrl+F` or `Ctrl+B` in the detail pane
- **THEN** the README scrolls down or up by one page

#### Scenario: Filter keeps g and G literal

- **WHEN** the filter is active and the user presses `g` or `G`
- **THEN** the character is added to the query and no jump occurs

### Requirement: Position indicator

The TUI SHALL display the position of the visible window within the current
list, and SHALL report the size of the current multi-selection whenever at least
one repository is selected. The reported selection count SHALL be the total
across all providers, not only the repositories visible in the current scope, so
the full basket size stays known while browsing a narrowed list.

#### Scenario: Indicator shows visible range and total

- **WHEN** a list is displayed and windowed
- **THEN** an indicator shows the visible row range and the total count
  (e.g. `41-60 of 213`)

#### Scenario: Indicator reports the selection count

- **WHEN** one or more repositories are multi-selected
- **THEN** the indicator also reports how many are selected
  (e.g. `41-60 of 213 · 4 selected`)

#### Scenario: Selection count is global

- **WHEN** repositories are selected across several owners and the user is
  viewing a single owner's list
- **THEN** the reported selection count is the total selection across all
  providers, even though only some selected rows are in scope

### Requirement: Owner level lists discovered owners

The TUI SHALL populate the owner level from the cached owner index, including
owners whose repositories have not yet been fetched.

#### Scenario: Discovered owners appear before their repos are fetched

- **WHEN** `all_owners` is enabled and owners have been discovered but not all
  fetched
- **THEN** the owner level lists every discovered owner, selectable regardless of
  whether its repositories are cached yet

### Requirement: Lazy per-owner repository fetch

The TUI SHALL fetch an owner's repositories the first time the user enters it and
cache the result; subsequent visits use the cache.

#### Scenario: Fetch on first entry

- **WHEN** the user enters an owner whose repositories have not been fetched
- **THEN** the TUI fetches them, shows a loading indicator while doing so, then
  displays and caches them

#### Scenario: Cached owner is instant

- **WHEN** the user enters an owner whose repositories are already cached
- **THEN** the repositories display immediately without re-fetching

#### Scenario: Refresh re-fetches the current owner

- **WHEN** the user triggers refresh while viewing an owner
- **THEN** that owner's repositories are re-fetched and the cache updated

### Requirement: Fetch progress on owner entry

The TUI SHALL show textual progress with a bar while lazily fetching an owner's
repositories on entry.

#### Scenario: Spinner then determinate bar

- **WHEN** the user enters an unfetched owner
- **THEN** the TUI shows an indeterminate spinner until the total is known, then
  a determinate progress bar and a line describing the current step (e.g.
  "fetching <owner> page i/n — N repos")

#### Scenario: Progress advances per page

- **WHEN** each page of the owner completes
- **THEN** the bar and the textual description update to reflect pages done and
  repos fetched so far

### Requirement: Cancel the current fetch

The TUI SHALL let the user cancel the in-flight fetch.

#### Scenario: Esc cancels and backs out

- **WHEN** the user presses Esc during an owner fetch
- **THEN** the fetch is cancelled, the owner is left unfetched, and the UI
  returns to the owner list without caching partial results

#### Scenario: Partial results are transient

- **WHEN** a fetch is cancelled or fails partway
- **THEN** any partial repositories are not presented as the owner's complete set
  and are not cached

### Requirement: Interactive facet filters

The TUI SHALL provide tri-state facet filters for fork status, archived status
and multi-selection membership, and a value-cycle filter for visibility, applied
to the currently cached repositories and composed with the fuzzy filter.

#### Scenario: Fork facet narrows the list

- **WHEN** the user cycles the fork facet to `only` or `hide`
- **THEN** the list shows only forks, or excludes forks, respectively

#### Scenario: Archived facet narrows the list

- **WHEN** the user cycles the archived facet to `only` or `hide`
- **THEN** the list shows only archived, or excludes archived, respectively

#### Scenario: Selected facet narrows the list

- **WHEN** the user cycles the selected facet to `only` or `hide`
- **THEN** the list shows only multi-selected repositories, or excludes them,
  respectively

#### Scenario: Visibility facet cycles values

- **WHEN** the user cycles the visibility facet through `all` → `public` →
  `private` → `internal`
- **THEN** the list is limited to repositories of the selected visibility (all
  when `all`)

#### Scenario: Facets compose with fuzzy search

- **WHEN** one or more facets are active and a fuzzy query is entered
- **THEN** the visible repositories satisfy every active facet AND the fuzzy
  query

#### Scenario: Active facets are visible

- **WHEN** any facet is not `all`
- **THEN** the UI indicates the active facet states (e.g. `fork:hide vis:private`)

### Requirement: Hint when a facet cannot match cached data

The TUI SHALL indicate when a facet selection matches nothing because that data
was excluded before caching.

#### Scenario: Only-archived with archived not cached

- **WHEN** the archived facet is set to `only` but archived repositories were not
  cached (config excluded them)
- **THEN** the UI shows a hint explaining that archived repos are not cached,
  rather than an unexplained empty list

### Requirement: Filtering interacts with the viewport

The TUI SHALL recompute the scrolling window against the filtered list.

#### Scenario: Changing a facet resets the window

- **WHEN** a facet selection changes
- **THEN** the list re-filters and the scroll window resets to the top with the
  cursor on the first row

### Requirement: Enter opens the repository detail view

At the repository level the TUI SHALL open a detail view on Enter; cloning is
triggered only by `c`.

#### Scenario: Enter drills into details

- **WHEN** the user presses Enter on a repository row
- **THEN** the detail view for that repository opens (Enter no longer clones)

#### Scenario: Clone is on c

- **WHEN** the user presses `c` on a repository row or selection
- **THEN** the repository (or selection) is cloned as before

### Requirement: Detail view content and navigation

The detail view SHALL show the repository's metadata and its rendered README, and
allow scrolling, opening, cloning, refreshing and going back.

#### Scenario: Metadata and README shown

- **WHEN** the detail view is displayed
- **THEN** it shows description, stars, topics, language, last-updated and
  visibility, plus the scrollable rendered README

#### Scenario: Loading indicator while fetching

- **WHEN** details are being fetched on first open
- **THEN** a loading indicator is shown until they arrive

#### Scenario: Back returns to the repo list

- **WHEN** the user presses Esc in the detail view
- **THEN** the view returns to the repository list at the prior position

### Requirement: Repository list sorting

The system SHALL let the user sort the repository list by name or by last-updated
time, in ascending or descending direction, while preserving the provider/cache
fetch order as the default and as a selectable state.

#### Scenario: Default is fetch order

- **WHEN** the repository list is first shown and the user has not chosen a sort
- **THEN** repositories appear in the provider/cache fetch order (no sort applied)

#### Scenario: Cycle the sort key

- **WHEN** the user presses `s`
- **THEN** the active sort key advances through the cycle `none → name →
  last-updated → none`, and the visible list reorders accordingly (with `none`
  restoring fetch order)

#### Scenario: Sort by name

- **WHEN** the active sort key is name in ascending direction
- **THEN** repositories are ordered case-insensitively by name A→Z

#### Scenario: Sort by last-updated

- **WHEN** the active sort key is last-updated in descending direction
- **THEN** repositories are ordered by `UpdatedAt` with the most recently updated
  first

#### Scenario: Reverse the direction

- **WHEN** a sort key other than `none` is active and the user presses `S`
- **THEN** the sort direction toggles between ascending and descending and the
  visible list reorders accordingly

#### Scenario: Sort applies after filtering

- **WHEN** a fuzzy filter query is active and a sort key is selected
- **THEN** the sort orders only the filtered (visible) repositories, not the
  hidden ones

#### Scenario: Active sort is shown in the footer

- **WHEN** a sort key other than `none` is active
- **THEN** the footer help bar indicates the active sort key and direction

### Requirement: Filter scopes to the current navigation level

The fuzzy filter SHALL narrow the items of the current navigation level, not
always the repository list.

#### Scenario: Filtering at the owners level filters organizations

- **WHEN** the user is at the owners level and types a filter query
- **THEN** the owner/organization list is narrowed to fuzzy matches (the view
  does not switch to repositories)

#### Scenario: Filtering at the providers level filters providers

- **WHEN** the user is at the providers level and types a filter query
- **THEN** the provider list is narrowed to fuzzy matches

#### Scenario: Filtering at the repos level filters repositories

- **WHEN** the user is at the repos level and types a filter query
- **THEN** the repository list is narrowed to fuzzy matches (as before)

#### Scenario: Match is against the raw name

- **WHEN** an owner label carries a decoration such as "(not fetched)"
- **THEN** the fuzzy query matches the raw owner name, not the decoration

### Requirement: Enter drills the filtered item at its level

While filtering, a single Enter SHALL act on the highlighted item using the
current level's normal behavior (drilling into a provider or owner, or opening /
switching a repository), then leave filter-input mode.

#### Scenario: Enter on a filtered owner drills in

- **WHEN** the owner list is filtered and the user presses Enter on a match
- **THEN** the app drills into that owner's repositories in a single press

### Requirement: Filter clears on level change

The filter SHALL be cleared when the navigation level changes.

#### Scenario: Drilling in starts unfiltered

- **WHEN** the user drills into a level while a filter is active
- **THEN** the new level is shown unfiltered

#### Scenario: Going back starts unfiltered

- **WHEN** the user navigates back while a filter is active
- **THEN** the filter is cleared

### Requirement: Completed lazy fetch displays without restart

When a lazy per-owner fetch completes successfully, the TUI SHALL display that
owner's repositories immediately, without requiring a restart.

#### Scenario: Repos appear right after fetching a new owner

- **WHEN** the user enters a not-yet-fetched owner and the fetch completes
- **THEN** the owner's repositories are shown in the current session (the cache
  is committed before the completion is handled)

#### Scenario: Fetch always reaches a terminal state

- **WHEN** a lazy fetch ends — success, failure, or cancellation
- **THEN** the TUI leaves the "fetching…" state (a terminal event is always
  delivered)

### Requirement: Self account is an ordinary owner, pinned and distinguished

The TUI SHALL present the self account as an ordinary owner identified by its
real login (the configured `username`). It SHALL pin the self account first in
the owner list and SHALL visually distinguish it from organization owners.
Entering the self owner SHALL scope the repository list to only that account's
repositories.

#### Scenario: Self owner is pinned first and distinguished

- **WHEN** the owner level is displayed for a provider
- **THEN** the self account (the configured `username`) appears first in the
  owner list and is visually distinguished (e.g. a distinct color) from
  organization owners

#### Scenario: Self owner label is the real login

- **WHEN** the self account is shown in the owner list
- **THEN** its label is the configured `username`, not a generic placeholder
  such as "(your account)"

#### Scenario: Entering the self owner scopes to its own repos

- **WHEN** the user enters the self owner
- **THEN** only repositories whose owner equals the configured `username` are
  shown, not every repository for the provider

### Requirement: Launch-selected TUI mode

The TUI SHALL run in a mode selected at launch: the `--mode <name>` flag when
given, otherwise the configured `default_mode`, otherwise the built-in
`management` mode. The mode determines the chrome and the primary action for the
session.

#### Scenario: Flag overrides default

- **WHEN** the TUI is launched with `--mode multiplex`
- **THEN** it runs in multiplex mode regardless of `default_mode`

#### Scenario: Falls back to configured default

- **WHEN** no `--mode` flag is given
- **THEN** the TUI runs in `default_mode`, or the built-in `management` mode when
  none is configured

#### Scenario: Unknown mode name errors

- **WHEN** `--mode` names a mode that is not configured
- **THEN** the TUI exits with an actionable error naming the unknown mode

### Requirement: Mode-aware header and footer element slots

The TUI SHALL render the header and footer from the active mode's ordered
element lists, placing each named element in its region; the repository list is
always the body. Inactive conditional elements (e.g. the filter when not
filtering) SHALL be skipped, and the available list height SHALL derive from the
rendered chrome (wrap-aware). An empty list renders no chrome for that region.

#### Scenario: Elements render per active mode in order

- **WHEN** the active mode lists header/footer elements
- **THEN** they render in that region in order, with the repository list between
  them

#### Scenario: Empty slot renders no chrome

- **WHEN** the active mode's header or footer is empty (e.g. multiplex)
- **THEN** no lines are rendered for that region and the body uses the space

#### Scenario: Height tracks rendered chrome

- **WHEN** elements are added, removed, inactive, or wrap to multiple lines
- **THEN** the available list-row count reflects the actual rendered header and
  footer height

### Requirement: Multiplex primary action clones then switches

In multiplex mode, activating a repository SHALL ensure it is cloned and then run
the mode's `switch_command` for that repository. If cloning is required it SHALL
happen first, asynchronously, showing a cancellable centered progress popup with
a determinate bar; if it fails the switch SHALL NOT run. On a successful switch
the TUI SHALL exit cleanly (status 0).

#### Scenario: Uncloned repo shows a clone popup then switches

- **WHEN** the user activates a repository that is not yet cloned in multiplex
  mode
- **THEN** the TUI shows a centered progress popup with a determinate bar while
  cloning to the templated target, and on success runs the `switch_command`

#### Scenario: Already-cloned repo switches immediately

- **WHEN** the user activates an already-cloned repository in multiplex mode
- **THEN** the TUI runs the `switch_command` without re-cloning or showing the
  clone popup

#### Scenario: Successful switch exits the program

- **WHEN** the `switch_command` runs successfully
- **THEN** the TUI quits cleanly with exit status 0

#### Scenario: Clone failure aborts the switch

- **WHEN** the required clone fails
- **THEN** the `switch_command` is not run, the popup closes, and the failure is
  reported without exiting

#### Scenario: Clone can be cancelled

- **WHEN** the user presses Esc while the clone popup is shown
- **THEN** the clone is cancelled, the popup closes, no switch runs, and the TUI
  stays open

### Requirement: switch_command is rendered and executed shell-safely

The TUI SHALL render the active mode's `switch_command` as a Go text/template
against the selected repository — including a `Target` field holding the resolved
local clone path, and a `Collection` field holding the name of the collection
whose repository list is active, alongside the clone-path fields — then execute
it without a shell by splitting the rendered string into arguments using
shell-quoting rules, so repository, owner or collection names cannot inject shell
behavior.

The `Collection` field SHALL be the active collection's name whether that scope
was entered by the launch option or by navigating into a collection in the TUI,
and SHALL be the empty string wherever no collection scopes the list (the
combined view or an owner drill-down). No substitute value SHALL be invented for
that case; a configuration that wants a different name per scope expresses it
with a template conditional.

#### Scenario: Template has access to the local path

- **WHEN** a `switch_command` references `{{.Target}}`
- **THEN** it receives the repository's resolved local clone path

#### Scenario: Template has access to the active collection

- **WHEN** a `switch_command` references `{{.Collection}}` while the user is in a
  collection's repository list
- **THEN** it receives that collection's name, so a command can name a session
  after the collection and a window after the repository

#### Scenario: Collection is empty outside a collection

- **WHEN** a `switch_command` references `{{.Collection}}` while the user is in
  the combined view or an owner's repository list
- **THEN** it renders as the empty string, and a template conditional (for
  example falling back to the provider short and owner) is how a configuration
  chooses another name

#### Scenario: Names with metacharacters do not inject

- **WHEN** a repository, owner or collection name contains spaces or shell
  metacharacters and appears in the rendered command
- **THEN** it is passed as a single literal argument, not interpreted by a shell

#### Scenario: Command result is surfaced

- **WHEN** the executed command exits non-zero
- **THEN** the TUI reports the failure rather than silently continuing

### Requirement: Combined all-repositories view

The TUI SHALL provide a combined, cross-provider view that lists every cached
repository across all providers and owners in one flat list, reachable from an
"All repositories" entry in the provider list. The view SHALL reuse the existing repository
row behavior (fuzzy filter, facet filters, sort, single and bulk clone, and
detail) applied across the whole set. Leaving the view SHALL return to the
provider list.

#### Scenario: Enter the combined view

- **WHEN** the user selects the "All repositories" entry in the provider list
- **THEN** the TUI shows a flat list of every cached repository across all
  providers and owners, and back/Esc returns to the provider list

#### Scenario: Rows are disambiguated by provider and owner

- **WHEN** the combined list is displayed
- **THEN** each row is labeled so its provider and owner are unambiguous
  (a provider short code plus `owner/name`)

#### Scenario: Filters and sort apply across the whole set

- **WHEN** the user applies the fuzzy filter, a facet filter, or a sort while in
  the combined view
- **THEN** it applies across all providers and owners, not a single provider or
  owner

#### Scenario: Actions work regardless of provider

- **WHEN** the user opens the detail view for, or clones (single or bulk), a row
  in the combined view
- **THEN** the action uses that row's own provider and resolved target,
  independent of any drilled-down selection

### Requirement: Combined view reports cache completeness

The combined view SHALL indicate how complete the underlying cache is, so a
partially-fetched cache is visible rather than silently incomplete.

#### Scenario: Completeness is shown

- **WHEN** the combined view is displayed
- **THEN** it shows the number of repositories and how many owners are loaded out
  of the total known owners (e.g. "3/8 owners loaded")

#### Scenario: Incomplete cache hints at refresh

- **WHEN** some known owners have not been fetched
- **THEN** the view indicates that a refresh will load the remaining owners

### Requirement: Full cross-provider refresh from the combined view

The combined view SHALL offer a full refresh that re-fetches every owner across
every provider, updating the cache, with progress feedback, so the user can make
the overview complete and current.

#### Scenario: Refresh fetches all providers and owners

- **WHEN** the user triggers refresh in the combined view
- **THEN** the TUI re-fetches every owner across every provider, shows progress
  while doing so, and updates the combined list and the cache on completion

#### Scenario: Per-provider refresh is atomic

- **WHEN** a provider's refresh during a combined refresh fails or is interrupted
- **THEN** that provider's previously cached repositories remain intact (each
  provider commits only on a complete refresh)

### Requirement: Navigate the list while filtering

While the fuzzy filter is being typed, the TUI SHALL let the user move the
selection without leaving filter-input mode. Vertical navigation keys move the
selection; printable keys continue to edit the query. The selection SHALL reset
to the top only when the query text changes, so navigating does not lose the
highlight.

#### Scenario: Arrows move the selection while filtering

- **WHEN** the filter input is active and the user presses Up or Down (or PgUp /
  PgDn, or Ctrl+P / Ctrl+N)
- **THEN** the highlighted row moves within the filtered list while the filter
  input stays focused and the query is unchanged

#### Scenario: Typing narrows and resets to the top

- **WHEN** the user changes the filter query text
- **THEN** the list re-filters and the selection resets to the first row

#### Scenario: Navigation preserves the highlight

- **WHEN** the user moves the selection and then presses a navigation key again
  without changing the query
- **THEN** the highlight is preserved and moves from its current position (it is
  not reset to the top)

#### Scenario: Letter keys still type

- **WHEN** the user presses a printable key such as `j` or `k` while filtering
- **THEN** it is appended to the query (it does not move the selection)

### Requirement: Multiplex mode hides multiselect

In multiplex mode the repository list SHALL NOT show the multi-select checkbox,
and the selection-toggle keys — including the selection-and-advance keys usable
while filtering — SHALL have no effect, because the primary action operates on a
single repository.

#### Scenario: No checkbox in multiplex

- **WHEN** the repository list is shown in multiplex mode
- **THEN** rows are rendered without the `[ ]`/`[x]` multi-select column

#### Scenario: Selection toggle is inert in multiplex

- **WHEN** the user presses any selection-toggle key in multiplex mode, whether
  in list navigation or while filtering
- **THEN** nothing is selected and the list is unchanged

#### Scenario: Multiselect remains in management

- **WHEN** the repository list (including the combined view) is shown in
  management mode
- **THEN** the multi-select checkbox and toggle continue to work

### Requirement: Start in the combined view at launch

The TUI SHALL support launching directly into the combined cross-provider flat
view (one level deeper than the provider list), independent of the active mode.

#### Scenario: Flat-list launch

- **WHEN** the TUI is launched with the flat-list option (`--flatlist`)
- **THEN** it opens in the combined flat repository list rather than the provider
  list, and back/Esc returns to the provider list

#### Scenario: Composes with mode selection

- **WHEN** the TUI is launched with both the flat-list option and `--mode
  multiplex`
- **THEN** it opens the flat list in multiplex mode (selecting a repo clones if
  needed, switches, and exits)

### Requirement: Footer is pinned to the bottom of the viewport

The TUI SHALL render the footer chrome at the bottom of the viewport. When the
body is shorter than the available space, the empty space SHALL appear between
the body and the footer (the header stays at the top and the body directly below
it), not below the footer.

#### Scenario: Short list pins the footer to the bottom

- **WHEN** the list has fewer rows than fit the viewport and the terminal height
  is known
- **THEN** the footer's last line is the last line of the viewport, and the gap
  is between the body and the footer

#### Scenario: Full list is unchanged

- **WHEN** the list fills the viewport
- **THEN** no padding is added and the footer remains at the bottom as before

#### Scenario: Unknown height adds no padding

- **WHEN** the terminal height is not yet known
- **THEN** no padding is applied (the view renders as before)

### Requirement: Prefetch details on navigation

At the repository level, the TUI SHALL prefetch the highlighted repository's
details in the background once the cursor settles on it, so opening the detail
view is instant when the prefetch has completed. Prefetching SHALL be debounced
(rapid cursor movement does not fire a fetch per row), at most one prefetch runs
at a time, a superseded prefetch is cancelled, and an already-cached repository
is not prefetched.

#### Scenario: Settling on a repo warms its details

- **WHEN** the cursor settles on a repository row whose details are not cached
- **THEN** a background prefetch fetches and caches its details, so a subsequent
  Enter opens the detail view from cache without a network wait

#### Scenario: Rapid scrolling does not fetch every row

- **WHEN** the cursor moves quickly across several rows
- **THEN** prefetches for intermediate rows are debounced/cancelled and only the
  row the cursor settles on is prefetched

#### Scenario: Prefetch result does not disturb the current view

- **WHEN** a background prefetch completes for a repository other than the one
  currently open
- **THEN** the visible view is not changed by the prefetch (it only warms the
  cache)

### Requirement: Filter-active launch

The TUI SHALL support launching directly into the combined cross-provider flat
view with the fuzzy filter already active and focused, via a `--filter` launch
option. Because the fuzzy filter only means "search repositories" at the repos
level, `--filter` SHALL imply the flat combined view (equivalent to passing the
flat-list option as well); the first keystroke after launch narrows the
repository list. The filter-active launch SHALL reuse the existing filter input,
key handling, and mode chrome unchanged.

#### Scenario: Filter-active launch opens the flat list filtering

- **WHEN** the TUI is launched with the filter option (`--filter`)
- **THEN** it opens in the combined flat repository list with the fuzzy filter
  active and focused, so typing immediately narrows the list without pressing
  `/` first

#### Scenario: Filter option implies the flat list

- **WHEN** the TUI is launched with `--filter` but without the flat-list option
- **THEN** it opens in the combined flat repository list (as if the flat-list
  option were also given), not the provider list

#### Scenario: Composes with multiplex mode

- **WHEN** the TUI is launched with both `--filter` and `--mode multiplex`
- **THEN** it opens the flat list filtering in multiplex mode, so the user can
  type a repository name and press Enter to clone-if-needed and run the
  `switch_command`

#### Scenario: First Esc stops filtering, second Esc goes one level up

- **WHEN** the TUI was launched filter-active and the user presses Esc
- **THEN** the first Esc clears the query and stops filtering, leaving the user
  in the combined flat repository list, and a second Esc backs the flat view out
  to the provider list

### Requirement: Select repositories while filtering

The TUI SHALL let the user toggle a repository's multi-selection while the fuzzy
filter input is focused, without altering the query. A dedicated
selection-and-advance key (`Tab`) SHALL toggle the highlighted repository and
move the cursor down; its reverse (`shift+Tab`) SHALL toggle and move up. These
keys SHALL work both while filtering and in list navigation, where `space` keeps
its existing toggle-in-place behavior. Because the multi-selection is held on the
underlying repository set rather than on the filtered view, selections SHALL
survive query changes, facet changes, sorting and navigation, so the user can
narrow, pick, re-narrow and pick again. The keys SHALL be inert at the provider
and owner levels and in multiplex mode.

#### Scenario: Toggle selection with the query focused

- **WHEN** the filter input is focused with a query typed and the user presses
  the selection-and-advance key
- **THEN** the highlighted repository is selected, the cursor moves to the next
  row, and the query text is unchanged (no character is inserted and the visible
  window is not reset)

#### Scenario: Space stays a filter character

- **WHEN** the filter input is focused and the user presses `space`
- **THEN** a space is inserted into the query as a term separator and nothing is
  selected

#### Scenario: Selections survive re-filtering

- **WHEN** repositories are selected under one query and the user then replaces
  the query with a different one and selects more
- **THEN** all repositories selected under either query remain selected

#### Scenario: Reverse toggle moves up

- **WHEN** the user presses the reverse selection key
- **THEN** the highlighted repository is toggled and the cursor moves to the
  previous row

### Requirement: Selection basket facet

The TUI SHALL provide a tri-state `selected` facet that narrows the repository
list to the current multi-selection (`only`), excludes it (`hide`), or applies no
constraint (`all`), so the user can review the repositories they have picked
after the queries that found them are gone. It SHALL compose with the other
facets and the fuzzy query like any facet, appear in the active-facet display,
and leave the selection togglable from within the narrowed list.

#### Scenario: Review the selection

- **WHEN** repositories have been selected under several different queries and
  the user cycles the `selected` facet to `only`
- **THEN** the list shows the selected repositories that are in the current
  scope, regardless of the query that selected them

#### Scenario: Un-pick from the basket

- **WHEN** the `selected` facet is `only` and the user toggles a visible row off
- **THEN** that repository is deselected and leaves the narrowed list

#### Scenario: Basket facet is displayed

- **WHEN** the `selected` facet is not `all`
- **THEN** the active-facet display includes it (e.g. `selected:only`)

### Requirement: Add the selection to a collection

The TUI SHALL provide an action that adds the multi-selected repositories to a
user-defined collection. The action SHALL open a modal listing the existing
collections with their member counts plus an entry that creates a new collection
by prompting for a name. Committing SHALL persist the membership, report how many
repositories were added and how many were already members, and clear the
multi-selection. Cancelling SHALL leave both the store and the selection
unchanged.

#### Scenario: Add to an existing collection

- **WHEN** repositories are selected and the user chooses an existing collection
  in the modal
- **THEN** the repositories are added to that collection, the store is persisted,
  the status reports the added and already-member counts, and the selection is
  cleared

#### Scenario: Create a collection while adding

- **WHEN** the user chooses the new-collection entry, types a name and commits
- **THEN** the collection is created with the selected repositories as its
  members

#### Scenario: New name collides with an existing collection

- **WHEN** the typed name is already used by a collection
- **THEN** the modal reports the collision and the store is unchanged

#### Scenario: Cancelling changes nothing

- **WHEN** the modal is dismissed without committing
- **THEN** no collection is created or modified and the repositories stay
  selected

#### Scenario: No selection

- **WHEN** the action is triggered with no repository selected
- **THEN** the highlighted repository is offered instead, or the action reports
  that there is nothing to add, rather than committing an empty change

### Requirement: Collections navigation level

The TUI SHALL expose the user-defined collections as a navigation level reached
from a synthetic `Collections` entry at the provider level. That level SHALL list
the collections with their member counts, and entering a collection SHALL show
its members as a flat cross-provider repository list scoped to that collection,
with the same filtering, facets, sorting, cloning and primary action as the
combined view. Navigating back SHALL return from a collection to the collections
list and from there to the provider level. Members that cannot be resolved
against the cache SHALL be rendered dim and identified as unresolved, not
omitted.

#### Scenario: Browse a collection

- **WHEN** the user selects the `Collections` entry and enters a collection
- **THEN** the repositories in that collection are listed across providers and
  owners, and the filter, facets and sort apply to them

#### Scenario: Back navigation unwinds the collection levels

- **WHEN** the user navigates back from a collection's repository list
- **THEN** the collections list is shown, and a further back navigation returns
  to the provider level

#### Scenario: Unresolved members are visible

- **WHEN** a collection contains a member that is not in the cache
- **THEN** the row is shown dim and marked as unresolved rather than being hidden

#### Scenario: Collection scoping composes with the primary action

- **WHEN** a collection's repository list is shown in multiplex mode and the user
  presses Enter on a member
- **THEN** the repository is cloned if needed and the `switch_command` runs, as in
  the combined view

### Requirement: Manage collections from the TUI

The TUI SHALL support the full lifecycle of a collection without leaving the
application: removing members from within a collection's repository list,
renaming a collection, and deleting a collection. Removal SHALL act on the
multi-selection when one exists and otherwise on the highlighted member.
Deleting a collection SHALL require confirmation. Every mutation SHALL persist
immediately and report its outcome in the status line.

#### Scenario: Remove members from a collection

- **WHEN** the user removes the selected (or highlighted) members inside a
  collection's repository list
- **THEN** they are no longer members, the list refreshes, the change is
  persisted, and the repositories themselves are untouched on disk

#### Scenario: Rename a collection

- **WHEN** the user renames a collection from the collections list and commits an
  unused name
- **THEN** the collection is renamed in place with its members intact; a name
  already in use is refused with an error

#### Scenario: Delete a collection with confirmation

- **WHEN** the user triggers delete on a collection
- **THEN** a confirmation is required, and only on confirmation is the collection
  removed and the store persisted; cancelling leaves it untouched

#### Scenario: Deleting a collection does not touch clones

- **WHEN** a collection is deleted
- **THEN** no repository is removed from disk — a collection is a view, not
  storage

### Requirement: Launch into a collection

The TUI SHALL support launching directly into a collection's repository list via
a `--collection <name>` launch option, composing with the mode selection and the
filter-active launch options. An unknown collection name SHALL fail with a clear
error and a non-zero exit rather than opening an empty list.

#### Scenario: Launch scoped to a collection

- **WHEN** the TUI is launched with `--collection terraform-modules`
- **THEN** it opens in that collection's flat cross-provider repository list

#### Scenario: Composes with multiplex and filter-active launch

- **WHEN** the TUI is launched with `--collection`, `--mode multiplex` and
  `--filter`
- **THEN** it opens the collection's list filtering in multiplex mode, so typing
  and pressing Enter clones-if-needed and runs the `switch_command` within that
  collection

#### Scenario: Unknown collection name

- **WHEN** the TUI is launched with a collection name that does not exist
- **THEN** it exits non-zero with an error naming the unknown collection

### Requirement: About popup

The TUI SHALL provide an about popup that shows the running binary's resolved
version, its Go runtime and platform, the license and copyright, the project
source URL, and credits.

#### Scenario: About popup shows build and project details

- **WHEN** the user opens the about popup
- **THEN** it shows the resolved version, the Go runtime and `GOOS/GOARCH`,
  `MIT` with the copyright line, `github.com/mipmip/hip`, and
  `Pim Snel, et al`

#### Scenario: Resolved version matches the CLI

- **WHEN** the binary was built with a version override
- **THEN** the popup shows that resolved version, matching `hip version`,
  rather than the embedded fallback

#### Scenario: About popup opens from every level

- **WHEN** the user presses `?` outside the filter and outside another modal
- **THEN** the popup opens at the current navigation level and TUI mode

#### Scenario: About popup closes and swallows other keys

- **WHEN** the popup is open and the user presses `?` or `esc`
- **THEN** it closes; any other key is ignored

#### Scenario: Filter input keeps the question mark

- **WHEN** the filter is active and the user types `?`
- **THEN** the character is added to the query and the popup does not open

#### Scenario: Built-in footers advertise the about key

- **WHEN** a built-in list, detail, or multiplex footer is shown
- **THEN** it includes `?: about`

### Requirement: Launch the create-repository wizard

The TUI SHALL open a create-repository wizard from the provider, owner and
repository list levels with `n`. It SHALL preselect the provider and owner
already in scope. The key SHALL be inactive in the detail view, while filtering,
and while another modal owns the screen.

#### Scenario: Launch from the provider level
- **WHEN** the user presses `n` on the provider list
- **THEN** the wizard opens and asks for the provider

#### Scenario: Launch from the owner level
- **WHEN** the user presses `n` on an owner's repository list
- **THEN** the wizard opens with that provider and owner preselected

#### Scenario: Launch from the repository level
- **WHEN** the user presses `n` on a repository row
- **THEN** the wizard opens with that repository's provider and owner preselected

#### Scenario: Detail view
- **WHEN** the user presses `n` in the detail view
- **THEN** nothing happens

#### Scenario: Filtering
- **WHEN** the filter input is active
- **THEN** `n` remains a query character

### Requirement: Choose the repository owner and visibility

The wizard SHALL offer only the self account, configured owners and discovered
owners as the repository owner. It SHALL offer public and private visibility,
defaulting to private.

#### Scenario: Owner picker
- **WHEN** the wizard asks for the owner
- **THEN** the choices are limited to the known owners for the selected provider

#### Scenario: Visibility default
- **WHEN** the wizard reaches the visibility step
- **THEN** private is selected

#### Scenario: Public visibility
- **WHEN** the user selects public
- **THEN** the creation request uses public visibility

### Requirement: Prepare README and license choices

The wizard SHALL offer an embedded README template opened in the user's editor,
and a license choice of none, MIT, Apache-2.0 or GPL-3.0. The license holder
SHALL come from the git user name and the current year, prompting for the name
only when it is unavailable.

#### Scenario: Edit the README
- **WHEN** the user accepts the README step
- **THEN** the embedded template is opened in `$EDITOR`, falling back to `vi`

#### Scenario: Choose a license
- **WHEN** the user selects MIT, Apache-2.0 or GPL-3.0
- **THEN** the corresponding license text is written with the resolved holder and year

#### Scenario: Decline both
- **WHEN** the user declines README and license
- **THEN** the wizard proceeds without preparing local files

#### Scenario: Missing git user name
- **WHEN** a license is selected but no git user name is configured
- **THEN** the wizard prompts for the holder name before continuing

### Requirement: Review and execute creation

The wizard SHALL show a review of the chosen provider, owner, name, visibility,
README, license and checkout before creating. It SHALL show progress while
creating, add the new repository to the current list on success, and show the
error without discarding the wizard on failure.

#### Scenario: Confirm creation
- **WHEN** the user confirms the review
- **THEN** the wizard creates the remote, pushes any initial commit and updates the cache

#### Scenario: Creation succeeds
- **WHEN** creation succeeds
- **THEN** the wizard closes and the new repository is selected in the current list

#### Scenario: Creation fails
- **WHEN** remote creation or the initial push fails
- **THEN** the wizard remains open with the error and no cache entry is added

#### Scenario: Optional checkout
- **WHEN** creation succeeds with checkout requested
- **THEN** the repository is cloned after it has been added to the cache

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
