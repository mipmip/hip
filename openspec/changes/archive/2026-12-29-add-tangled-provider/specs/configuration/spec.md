# Spec Delta

## MODIFIED Requirements

### Requirement: Validate configuration

The system SHALL validate the configuration and reject invalid input with a
clear, actionable message.

#### Scenario: At least one provider is required

- **WHEN** the config defines no providers
- **THEN** validation fails with an error stating that at least one provider is
  required

#### Scenario: Provider names must be unique

- **WHEN** two providers share the same `name`
- **THEN** validation fails identifying the duplicated name

#### Scenario: Provider type must be known

- **WHEN** a provider has a `type` other than `github`, `codeberg`, `gitlab` or
  `tangled`
- **THEN** validation fails identifying the offending provider and type

#### Scenario: Required provider fields are present

- **WHEN** a provider is missing a required field (`name`, `type`, `short`, or
  `username`)
- **THEN** validation fails naming the missing field and the provider

## ADDED Requirements

### Requirement: Tangled knot configuration

A provider of type `tangled` SHALL accept an optional `knot` field naming the
knot host where new repositories are created. When omitted it SHALL default to
`knot1.tangled.sh`. The field SHALL be rejected on providers of other types.

#### Scenario: Knot omitted

- **WHEN** a `tangled` provider does not set `knot`
- **THEN** the loaded configuration uses `knot1.tangled.sh` for that provider

#### Scenario: Self-hosted knot configured

- **WHEN** a `tangled` provider sets `knot: knot.example.org`
- **THEN** the loaded configuration uses `knot.example.org` for that provider

#### Scenario: Knot on a non-Tangled provider

- **WHEN** a `github` provider sets `knot`
- **THEN** validation fails naming the provider and the `knot` field

### Requirement: Tangled knot SSH ports configuration

A provider of type `tangled` SHALL accept an optional `knot_ssh_ports` map from
knot host to SSH port. A self-hosted knot not in the map SHALL use port
`2222`. The map SHALL be rejected on providers of other types, and any entry
with an empty host or a port outside 1-65535 SHALL be rejected.

#### Scenario: Map omitted

- **WHEN** a `tangled` provider does not set `knot_ssh_ports`
- **THEN** every self-hosted knot uses port `2222`

#### Scenario: Ports for two knots

- **WHEN** a `tangled` provider sets `knot_ssh_ports` with `knot-a.example.org: 22`
  and `knot-b.example.org: 2200`
- **THEN** the loaded configuration uses port `22` for `knot-a.example.org`,
  `2200` for `knot-b.example.org` and `2222` for any other self-hosted knot

#### Scenario: Invalid port

- **WHEN** a `knot_ssh_ports` entry has port `70000`
- **THEN** validation fails naming the provider, the `knot_ssh_ports` field and
  the knot host

#### Scenario: Map on a non-Tangled provider

- **WHEN** a `gitlab` provider sets `knot_ssh_ports`
- **THEN** validation fails naming the provider and the `knot_ssh_ports` field

### Requirement: Tangled username is an AT Protocol handle

For a provider of type `tangled`, `username` SHALL hold the account's AT
Protocol handle. Each Tangled account SHALL be configured as its own provider
entry.

#### Scenario: Two Tangled accounts

- **WHEN** the config defines two `tangled` providers with different names,
  shorts and handles
- **THEN** both load and each lists only its own handle's repositories
