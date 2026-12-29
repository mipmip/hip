# Design

## Context

The GitHub, Codeberg and GitLab clients in `internal/provider/` are REST
clients built on `net/http`, with credentials from `ResolveToken` (CLI token,
then `auth.env`). Tangled is different: identity and repository declarations
live in AT Protocol records on the owner's PDS, git hosting lives on "knots",
and an index service (`api.tangled.org`) aggregates both. Repositories are
identified by their own DID; the declaration record on the owner's PDS maps a
slug to that DID.

Facts below come from the Tangled core repository and its lexicons
(`org.tangled.repo.*`, `org.tangled.git.*`, `org.tangled.feed.*`), read in
December 2026. Tangled replaced its earlier `sh.tangled.repo` record model in
2026; this design uses only the new model.

## Goals / Non-Goals

**Goals:**
- A `Tangled` client that satisfies the existing `Provider` interface with no
  changes to the interface, cache, sync or TUI.
- Hermetic unit tests: every HTTP endpoint (identity, PDS, index, knot) is
  injectable and mocked with `httptest`.

**Non-Goals:**
- OAuth, private repositories, pocket records, collaborators, issues, pulls.
- A general-purpose AT Protocol library. Only the handful of XRPC calls needed.

## Decisions

### Plain XRPC over net/http for reading, no SDK

XRPC is HTTP GET (queries) and POST (procedures) with JSON bodies, so the
existing client style fits directly. Alternatives: the `indigo` Go SDK pulls in
a large dependency tree and a `vendorHash` churn for a handful of calls. The
official `tangled` CLI (0.1.0, nixpkgs `tangled-cli`) has `repo view` for one
repository but no way to list an account's repositories, so it cannot replace
the read path.

### Create through the official CLI, app password as fallback

`tangled repo create` handles OAuth, several accounts (`--user`) and the knot
and PDS steps itself. When `auth.cli` is set and `exec.LookPath` finds it, the
client runs:

```
tangled repo create <name> --user <handle> --knot <knot> --visibility public \
  --default-branch main --template json --quiet [--description <d>]
```

with the headless environment from the CLI's agent skill (`NO_COLOR=1`,
`TANGLED_INTERACTIVE=never`, `TANGLED_HYPERLINKS=never`, `TANGLED_PAGER=cat`,
`TANGLED_DIFF_PAGER=cat`, `TANGLED_CONFIG_ITEMS=ui.graphics=none`,
`GIT_TERMINAL_PROMPT=0`). Stdout is not parsed: the returned `Repo` is built
from config (handle, knot, port map) and the name, like the XRPC route. On a
non-zero exit the stderr text is returned together with a pointer to `tangled
auth login <handle>`. Running the CLI and looking it up are struct fields, so
tests use a fake and never execute a real binary.

`ResolveToken` is still called with a nil token getter for the fallback route:
the CLI has no `auth token` command, so the gh/glab token convention does not
apply. When the CLI is configured but missing, the app password route runs.

### Endpoints per operation

| Operation        | Call                                                                  |
|------------------|-----------------------------------------------------------------------|
| Handle to DID    | `https://<handle>/.well-known/atproto-did`, then DNS TXT `_atproto.<handle>` |
| DID to PDS       | PLC directory (`https://plc.directory/<did>`) or `did:web` document    |
| List repos       | `org.tangled.repo.listRepos?subject=<ownerDID>`, `limit=100`, paged by `offset` and `total` |
| Repo metadata    | `org.tangled.repo.getRepoByRepoDid` per item (knot, default branch)   |
| Default branch   | `defaultBranch` from the index, else `main`                            |
| Stars            | `org.tangled.feed.countStars?subject=<repoDID>`                        |
| README           | knot `org.tangled.git.getBlob?repo=<repoDID>&path=README.md`, 404 = empty |
| Create           | see below                                                             |

The spike showed that `listRepos` items carry the manifest but not the knot or
default branch, so one `getRepoByRepoDid` call per repository follows. The
index `resolveHandle` endpoint returned 404 during the spike, hence the
well-known and DNS resolution.

### Base URLs are fields, defaulted in the constructor

`indexBase` (default `https://api.tangled.org`), `plcBase` (default
`https://plc.directory`) and the configured `knot` are struct fields, like
`Codeberg.base`. Tests point all of them at one `httptest.Server`. `api_url`
in config overrides `indexBase`, for symmetry with other providers.

### Clone URL derivation

A pure function `tangledURLs(knot, port, handle, name)`:
- knot `knot1.tangled.sh` maps to host `tangled.org`, SSH `git@tangled.org:<handle>/<name>`.
- any other knot: SSH `ssh://git@<knot>:<port>/<handle>/<name>`, HTTPS
  `https://<knot>/<handle>/<name>`.
- web URL is always `https://tangled.org/<handle>/<name>`.

The port is looked up in the provider's `knot_ssh_ports` map by the
repository's knot host, falling back to 2222. A map was chosen over one port
per provider because an account's repositories can live on several self-hosted
knots, each with its own SSH port. The map is per provider entry rather than
global, consistent with every other provider setting.

### Create flow (app password fallback)

```
env(auth.env) --> app password
  1. POST <pds>/xrpc/com.atproto.server.createSession {identifier: handle, password}
       --> accessJwt
  2. GET  <pds>/xrpc/com.atproto.server.getServiceAuth
          ?aud=did:web:<knot>&lxm=org.tangled.repo.createRepo&exp=now+60s
       --> token
  3. POST https://<knot>/xrpc/org.tangled.repo.createRepo
          Authorization: Bearer <token>
          {name, description?, defaultBranch: "main"}
       --> {did: repoDID}
  4. POST <pds>/xrpc/com.atproto.repo.putRecord
          {repo: ownerDID, collection: org.tangled.repo.declaration,
           rkey: lower(name), record: {repo: repoDID, createdAt}}
```

Validation (visibility, owner equals handle, credential present) happens before
step 1, so those errors make no requests. A failure at step 4 returns an error
that says the repository may exist on the knot, matching the wording style of
the existing "initial push fails" path in repo-creation.

The credential is resolved with the existing `ResolveToken` using the
provider's `auth`; no CLI getter is configured for Tangled. The token is an
app password, not a bearer token; the client exchanges it for a session per
create call. No session is cached on disk.

### Config additions

`Provider.Knot string` (yaml `knot`) and `Provider.KnotSSHPorts
map[string]int` (yaml `knot_ssh_ports`). `applyDefaults` sets `knot` to
`knot1.tangled.sh` for `tangled` providers; the 2222 fallback lives in the
lookup, not in the map. `Validate` rejects either field on other types,
rejects map entries with an empty host or a port outside 1-65535, and accepts
`tangled` as a type.

### Permission hint

`createPermissionHint` gets a Tangled case: "an AT Protocol app password in
<env> with access to the configured knot".

## Risks / Trade-offs

- [App-password session may be refused for `getServiceAuth` with this `lxm`]
  → the CLI route is the primary path; the fallback is covered by mocked tests.
- [A knot may create the repository with SHA-256 object IDs, while the create
  wizard runs `git init` (SHA-1) and pushes] → the CLI's own docs warn about
  this; the existing "push failed, remote may exist" path reports it, and the
  live check in task 6.4 shows whether `knot1.tangled.sh` does this.
- [CLI output and flags may change between versions] → only stable long flags
  are passed and stdout is ignored.
- [Knot may refuse handle-form clone URLs until the declaration record is
  indexed] → spike checks push right after create; fallback is the DID-form
  URL `git@<host>:<repoDID>` for the returned `Repo`.
- [Initial push needs the user's SSH key registered on Tangled] → documented
  in README; the existing "push failed, remote may exist" message covers it.
- [Index API is a third-party service with no stability promise] → all calls
  isolated in one file; mocked tests pin the expected shapes.
- [Owner handle in clone path contains dots, e.g. `foo.tngl.sh`] → acceptable;
  the default template yields `<short>.foo.tngl.sh/<repo>`, no code change.

## Migration Plan

Additive. Existing configs are unaffected. Rollback is removing the provider
entry.
