---
status: accepted
date: 2026-12-29
---

# Parse PromQL with Prometheus

## Context

CI needs to catch invalid syntax and argument types without a Prometheus server.

## Options

Standalone programs built with Go 1.27.5 for linux/amd64 with symbols stripped gave these results.

| Parser | Binary | Compiled modules | Modules in graph |
| --- | --- | --- | --- |
| Prometheus v0.317.0 | 7.6 MB | 15 | 258 |
| MetricsQL v0.87.6 | 4.1 MB | 4 | 6 |

MetricsQL accepted both `rate(x_total)` and `WITH` expressions. Prometheus rejected both.

## Decision

Use the Prometheus PromQL parser at the same version as the snapshot reader. Read vector selectors from the syntax tree.

## Consequences

The larger parser enforces PromQL types. The measurements describe standalone programs. dashsmith already imports Prometheus, so the figures cannot predict the increase in binary size.
