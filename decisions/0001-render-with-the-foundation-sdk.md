---
status: accepted
date: 2026-12-29
---

# Render with the Foundation SDK

## Context

Service repositories need Grafana JSON that works with file provisioning, sidecars and the Grafana operator.

## Options

- Grafana maintains typed Go builders in the Foundation SDK. The SDK is in public preview.
- Local Go structs avoid a dependency. We would have to track changes to the Grafana schema ourselves.
- Grafonnet needs Jsonnet and lacks official support.

## Decision

Use the Foundation SDK with the classic dashboard schema in `internal/render` only. Existing provisioning tools accept this format.

## Consequences

An SDK update can change the JSON. Review the golden file diff on each update. A switch to schema v2 changes the renderer without changing how the CLI reads specs.
