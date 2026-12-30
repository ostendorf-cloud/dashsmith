---
name: dashsmith
description: Build and check Grafana dashboards from YAML and Prometheus metrics. Use when adding a service dashboard, updating queries, or checking committed JSON in CI.
license: Apache-2.0
---

# dashsmith

- [Install the CLI](https://github.com/ostendorf-cloud/dashsmith/blob/main/docs/01.getting-started/1.first-dashboard.md) at the same version locally and in CI.
- Exercise the service, including error paths, before saving its Prometheus metrics as `service.prom`.
- Write `example-service.yaml` using the [spec](https://github.com/ostendorf-cloud/dashsmith/blob/main/docs/02.reference/1.spec.md) with UID `example-service`, a title, a description and at least one row with a panel and a PromQL query.
- To draft a new spec instead, run `dashsmith init --uid example-service service.prom`.
- Review the draft for missing series, grouping, units and PromQL label matchers.
- Keep the UID stable across edits.
- Generate the dashboard with `dashsmith build -o dashboards example-service.yaml`.
- Consult the [command reference](https://github.com/ostendorf-cloud/dashsmith/blob/main/docs/02.reference/2.commands.md) for flags and exit codes.
- Review and commit `example-service.yaml` and `dashboards/example-service.json` together.

## Never

- Never edit generated JSON by hand.
- Never rebuild in CI before checking the committed files.

## Check

- Run the read-only [CI check](https://github.com/ostendorf-cloud/dashsmith/blob/main/docs/01.getting-started/2.check.md) with the same output directory and all specs for the service together.
- Run `dashsmith check --metrics service.prom -o dashboards example-service.yaml`.
- Fail CI on drift or any other nonzero exit.
- Correct the YAML locally and regenerate the JSON before checking again.
- Package the checked, committed JSON with the service chart.
