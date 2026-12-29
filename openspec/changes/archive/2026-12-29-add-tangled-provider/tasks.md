# Tasks

## 1. Spike: verify the live service

- [x] 1.1 Run the read path live (handle resolution, `listRepos`, `getRepoByRepoDid`, `countStars`, `getBlob`) from a throwaway test with a build tag, never committed; verified by listing a real account's repositories with correct URLs, branch, details and README
- [x] 1.2 Record the real JSON shapes of `listRepos`, `getRepoByRepoDid`, `countStars` and `getBlob` (missing README) as anonymized test fixtures under `internal/provider/testdata/tangled/`; verified by checking that no handle, DID or email of the user remains in them
- [x] 1.3 Delete the throwaway spike test before committing; verified with `jj status`

## 2. Configuration

- [x] 2.1 Add `ProviderTangled` type and accept it in `Validate`; update the unknown-type error text; verified by config unit tests
- [x] 2.2 Add `Provider.Knot` (yaml `knot`), default `knot1.tangled.sh` for `tangled` in `applyDefaults`, reject `knot` on other types; verified by tests for omitted, custom and misplaced `knot`
- [x] 2.3 Add `Provider.KnotSSHPorts` (yaml `knot_ssh_ports`, host to port), reject it on other types and reject entries with an empty host or a port outside 1-65535; verified by tests for omitted map, two knots, invalid port and misplaced map

## 3. Tangled client: listing

- [x] 3.1 Add `internal/provider/tangled.go` with a `Tangled` struct (injectable `*http.Client`, index, PLC and knot base URLs) and register it in `NewDefaultRegistry`; verified by a registry test building a `tangled` provider
- [x] 3.2 Implement handle-to-DID resolution with an error naming provider and handle on failure; verified by mocked tests for success and unknown handle
- [x] 3.3 Implement offset-paged `listRepos` over the fetch/emit path (one progress event per page, total unknown) and map to `Repo` (owner = handle, description, default branch with `main` fallback, fork from `sourceTangled`, visibility `public`); verified by a mocked two-page test using the fixtures from 1.2
- [x] 3.4 Implement `tangledURLs(knot, port, handle, name)` for default and self-hosted knots, with the port looked up in `knot_ssh_ports` by knot host and falling back to 2222; verified by table tests including two knots with different ports for one owner and an unlisted knot
- [x] 3.5 `ListOwners` returns an empty list; `include_forks`/`include_archived` filtering applies; verified by unit tests

## 4. Tangled client: details and README

- [x] 4.1 Implement `RepoDetails` (stars via `countStars`, topics from manifest, empty language); verified by a mocked test
- [x] 4.2 Implement `Readme` via knot `getBlob`, returning `""` and nil on not-found; verified by mocked tests for present and missing README

## 5. Tangled client: create

- [x] 5.1 Pre-flight checks before any request: reject `private`, reject owner different from handle, require the app password from `auth.env`; verified by tests asserting zero requests hit the mock server
- [x] 5.2 Implement createSession, getServiceAuth, knot createRepo and putRecord; return a `Repo` with URLs for the configured knot; verified by a mocked test asserting request order, auth headers, `aud`/`lxm` and the declaration record body
- [x] 5.3 Error paths: auth failure gives the Tangled permission hint; putRecord failure says the repo may exist on the knot; verified by mocked tests
- [x] 5.4 Add the Tangled case to `createPermissionHint`; verified by its unit test

## 5b. Tangled client: create through the official CLI

- [x] 5b.1 When `auth.cli` is set and found on `PATH`, run `<cli> repo create <name> --user <handle> --knot <knot> --visibility public --default-branch main --template json --quiet [--description]` with the headless env; verified by a test with a fake runner asserting args, env and zero HTTP requests
- [x] 5b.2 CLI failure returns its stderr plus a `tangled auth login <handle>` pointer; CLI missing falls back to the app password; private and other-owner requests never run the CLI; verified by unit tests
- [x] 5b.3 The real runner passes the env and returns stderr on failure; verified by a test against `sh`

## 6. Docs and verification

- [x] 6.1 Update BRIEFING.md and README.md with a Tangled provider example (placeholder handle, `knot`, `knot_ssh_ports`, `auth.cli: tangled` with `tangled auth login`, `auth.env: HIP_TANGLED_TOKEN` as fallback, SSH key notes) and drop Tangled from the non-goal; verified by reading the rendered sections
- [x] 6.2 Update the provider list and non-goal in `openspec/config.yaml` context; verified with `openspec validate add-tangled-provider`
- [x] 6.3 Run `gofmt -l .` (empty) and `nix flake check` (build, tests, coverage gate pass)
- [x] 6.4 Manual check with the real config: `hip refresh` lists the Tangled repos of both accounts, and creating a repo from the TUI wizard through the `tangled` CLI succeeds, including the initial push; verified by the user

## Workflow follow-up

- Archive the change with `openspec archive add-tangled-provider`
- Commit with jj as Pim Snel, move `main`, `jj git push`
- Close bean `skull2-69ln` with a `## Summary of Changes` section
