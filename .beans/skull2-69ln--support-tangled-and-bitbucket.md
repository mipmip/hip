---
# skull2-69ln
title: support tangled
status: completed
type: task
priority: normal
created_at: 2026-08-18T09:30:05Z
updated_at: 2026-12-29T21:09:20Z
---

## Summary of Changes

- New provider type `tangled`: one entry per AT Protocol handle; listing, details and README over XRPC (index API plus hosting knot), no auth needed.
- Clone URLs follow the hosting knot; new config fields `knot` (default `knot1.tangled.sh`) and `knot_ssh_ports` (default 2222).
- Creating runs the official `tangled` CLI when `auth.cli: tangled` is set; app password via `auth.env` as fallback. Private repos rejected.
- Docs, example config and CHANGELOG updated; verified live (refresh, create with initial push, tmux switch).
- OpenSpec change archived as 2026-12-29-add-tangled-provider.
