# Concept of dashsmith

## Purpose

Store a Prometheus dashboard alongside the service it describes. Review changes to queries and panel settings in YAML without editing Grafana JSON by hand.

## Users

Service developers write queries and describe what a change in a metric means. Operators can use the same dashboard with different Prometheus data sources.

## What it does

The local `build` command reads one or more specs. It checks the fields, lays out panels and writes one read-only Grafana dashboard per UID. If a spec is invalid, it writes no files.

## What it does not do

- Delivery stays with the provisioning tool that already manages the Grafana instance. dashsmith needs no Grafana credentials.
- No server runs between builds. The command needs only local files and sends no telemetry.
- Log panels need a different query language and data source. The spec covers Prometheus queries only.
- No language model chooses queries. Authors control the expressions that reach Grafana.

## Basics

- The UID identifies a dashboard across builds.
- Rows group related panels on a 24-column grid.
- Variables select the data source, job and instance. Each expression specifies its own label matchers.
- The same spec and dashsmith version produce identical bytes in the [classic schema](decisions/0001-render-with-the-foundation-sdk.md).
