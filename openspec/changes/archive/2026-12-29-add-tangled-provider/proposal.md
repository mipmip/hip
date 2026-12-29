# Proposal

## Why

Tangled (tangled.org) is a git forge built on the AT Protocol, and it is the
forge the user wants to start using now. HIP supports only GitHub, Codeberg and
GitLab, so Tangled repositories can be neither browsed, synced nor created from
HIP. Bean `skull2-69ln`; Bitbucket was split off into its own bean.

## What Changes

- New provider type `tangled`, built as a native Go client that talks XRPC over
  HTTP for listing, details and README. The official `tangled` CLI (in
  nixpkgs as `tangled-cli`) cannot list an account's repositories, so it is
  used only for creating.
- One provider entry per AT Protocol handle. `username` holds the handle; two
  Tangled accounts are two provider entries.
- New per-provider config field `knot` (only meaningful for `tangled`), default
  `knot1.tangled.sh`. It selects the knot that hosts newly created repositories.
- Listing resolves the handle to a DID and lists the owner's repositories
  through the Tangled index API (`api.tangled.org`). Each repository's clone
  URLs come from the knot that hosts it, not from the configured knot.
- Repository creation is in scope from the start. With `auth.cli: tangled` and
  the CLI on `PATH`, HIP runs `tangled repo create`, so the CLI's OAuth login
  is used and no secret is stored for HIP. Without it, auth falls back to an AT
  Protocol app password from `auth.env` (documented name
  `HIP_TANGLED_TOKEN`): PDS session,
  service-auth token for the knot, `createRepo` on the knot, then the
  `org.tangled.repo.declaration` record on the owner's PDS.
- `ListOwners` returns nothing: Tangled has no organizations.
- Out of scope: private repositories (alpha on Tangled), OAuth in HIP itself,
  Bitbucket.
- The "providers beyond the three" non-goal in BRIEFING.md and the OpenSpec
  project context is updated to include Tangled.

## Capabilities

### New Capabilities

None. Tangled support extends the existing provider capabilities.

### Modified Capabilities

- `configuration`: `tangled` becomes a valid provider type; new `knot` field
  with its default.
- `provider-abstraction`: the registry builds a Tangled client, and Tangled is
  among the providers that implement creation.
- `provider-clients`: Tangled listing, clone URL derivation, details/README,
  repository creation, visibility mapping, and the private-repo rejection.

## Impact

- Code: new `internal/provider/tangled.go` (+ tests with mocked HTTP),
  `internal/provider/client.go` registry, `internal/config/config.go` (type,
  `knot` field, validation), create permission hint for Tangled.
- Docs: BRIEFING.md, README config example, `openspec/config.yaml` context.
- No new Go dependencies planned (plain `net/http` + `encoding/json`), so
  `vendorHash` should stay unchanged.
- Risk: the app-password route to a knot service-auth token is not yet tested
  against the live service; a spike is the first task.
