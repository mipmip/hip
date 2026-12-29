# Spec Delta

## MODIFIED Requirements

### Requirement: Self account fetched via the authenticated endpoint

Each provider client except Tangled SHALL fetch the self account's
repositories via the authenticated-user endpoint (which returns private
repositories) and all other owners via the organization/group endpoint. The
client SHALL identify the self account by comparing the requested owner to the
provider's configured `username`, not by an empty sentinel owner.

#### Scenario: Requested owner equals the configured username

- **WHEN** a fetch is requested for an owner equal to the provider's configured
  `username`
- **THEN** the client uses the authenticated-user repositories endpoint (e.g.
  GitHub `/user/repos` with owner affiliation), including private repositories

#### Scenario: Requested owner is an organization

- **WHEN** a fetch is requested for an owner different from the configured
  `username`
- **THEN** the client uses the organization/group repositories endpoint for that
  owner

#### Scenario: Fetched self repos carry the real owner login

- **WHEN** the self account's repositories are fetched
- **THEN** each returned repository is keyed by its real owner login (the
  configured `username`), so it matches how it is stored, scoped and displayed
  downstream

## ADDED Requirements

### Requirement: Tangled client lists repositories

The Tangled client SHALL resolve each requested owner handle to its DID and
list that owner's public repositories from the Tangled index API, following
the pagination cursor. Listing SHALL NOT require a credential.

#### Scenario: Paginated listing

- **WHEN** an owner has more repositories than one index page
- **THEN** the client follows the cursor and returns all repositories mapped to
  the `Repo` model, keyed by the owner's handle

#### Scenario: Listing without a credential

- **WHEN** no Tangled credential is configured
- **THEN** listing still succeeds for public repositories

#### Scenario: Handle cannot be resolved

- **WHEN** the owner handle does not resolve to a DID
- **THEN** the client returns an error naming the provider and the handle

### Requirement: Tangled clone URLs follow the hosting knot

The Tangled client SHALL derive each repository's clone and web URLs from the
knot that hosts that repository, independent of the configured `knot`.

#### Scenario: Repository on the default knot

- **WHEN** a repository is hosted on `knot1.tangled.sh`
- **THEN** its SSH URL is `git@tangled.org:<handle>/<name>`, its HTTPS URL is
  `https://tangled.org/<handle>/<name>` and its web URL is
  `https://tangled.org/<handle>/<name>`

#### Scenario: Repository on a self-hosted knot with a configured port

- **WHEN** a repository is hosted on a non-default knot listed in
  `knot_ssh_ports`
- **THEN** its SSH URL is `ssh://git@<knot>:<port>/<handle>/<name>` with the
  port from the map, and its HTTPS URL is `https://<knot>/<handle>/<name>`

#### Scenario: Repository on a self-hosted knot without a configured port

- **WHEN** a repository is hosted on a non-default knot not listed in
  `knot_ssh_ports`
- **THEN** its SSH URL uses port `2222`

#### Scenario: Repositories spread over several knots

- **WHEN** one owner has repositories on two different knots
- **THEN** each repository's clone URLs name its own knot

### Requirement: Tangled repository metadata mapping

The Tangled client SHALL map the repository description, default branch and
creation time into the `Repo` model, mark a repository as a fork when its
source is another Tangled repository, and report every listed repository as
`public` and not archived.

#### Scenario: Forked repository

- **WHEN** a repository's manifest names another Tangled repository as its
  source
- **THEN** `Fork` is true and `include_forks` applies to it

#### Scenario: Default branch unknown

- **WHEN** the default branch cannot be determined
- **THEN** `DefaultBranch` is `main`

### Requirement: Tangled has no owner discovery

The Tangled client SHALL return an empty owner list from discovery, since
Tangled has no organizations.

#### Scenario: all_owners on Tangled

- **WHEN** discovery runs for a Tangled provider
- **THEN** it returns no owners and no error, and the listing covers the
  configured handle and explicit `owners`

### Requirement: Tangled details and README

The Tangled client SHALL fetch a repository's star count and topics from the
Tangled API and its README from the hosting knot. A missing README SHALL yield
an empty result without error.

#### Scenario: Details fetched

- **WHEN** details are requested for a Tangled repository
- **THEN** the client returns its star count and topics, with an empty language

#### Scenario: Repository without README

- **WHEN** the knot reports no README file
- **THEN** the client returns an empty README and a nil error

### Requirement: Tangled client creates repositories

The Tangled client SHALL create a public repository on the configured knot.
Without a usable CLI it SHALL authenticate with an AT Protocol app password
read from the provider's `auth.env` and SHALL record the repository on the
owner's PDS so it appears on Tangled.

#### Scenario: Create in the self account with an app password

- **WHEN** the target owner is the configured handle, no CLI route applies and
  a valid app password is set
- **THEN** the repository is created on the configured knot, declared on the
  owner's PDS, and returned with clone URLs for that knot

#### Scenario: Missing credential

- **WHEN** the CLI route is not available and no app password is set in the
  configured env variable
- **THEN** creation fails with an error naming the provider and the env
  variable, before any network request

#### Scenario: Declaration fails after the knot created the repository

- **WHEN** the knot created the repository but writing the PDS record fails
- **THEN** the client returns an error stating that the repository may exist
  on the knot without being listed on Tangled

#### Scenario: Owner is not the configured handle

- **WHEN** the target owner differs from the configured handle
- **THEN** creation fails with an error before any request or CLI run, since
  a login can only create repositories for its own account

### Requirement: Tangled creates through the official CLI when configured

When the provider's `auth.cli` names a CLI found on `PATH`, the Tangled client
SHALL create the repository by running that CLI headless as `repo create`
for the configured handle and knot, using the CLI's own login.

#### Scenario: Create through the tangled CLI

- **WHEN** `auth.cli` is `tangled` and the `tangled` binary is on `PATH`
- **THEN** the client runs `tangled repo create` for the configured handle and
  knot without prompts, makes no HTTP request itself, and returns the
  repository with clone URLs for the configured knot

#### Scenario: CLI create fails

- **WHEN** the `tangled` CLI exits non-zero
- **THEN** creation fails with an error that includes the CLI's error output
  and tells the user to run `tangled auth login <handle>`

#### Scenario: CLI configured but not installed

- **WHEN** `auth.cli` is `tangled` but the binary is not on `PATH`
- **THEN** the client falls back to the app password from `auth.env`

### Requirement: Tangled rejects private repositories

The Tangled client SHALL reject a create request with `private` visibility
with an error stating that private Tangled repositories are not supported.

#### Scenario: Private create requested

- **WHEN** creation is requested with visibility `private`
- **THEN** the client returns an error, makes no network request and does not
  run the CLI
