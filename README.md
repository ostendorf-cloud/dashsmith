<div align="center">

<h1>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/wordmark-dark.svg">
    <img src=".github/assets/wordmark.svg" alt="dashsmith" height="48">
  </picture>
</h1>

**dashsmith builds Grafana dashboards from YAML and PromQL.**

[![License](https://img.shields.io/badge/license-Apache--2.0-00656e?style=flat-square&labelColor=24292f)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/ostendorf-cloud/dashsmith/check.yaml?label=CI&style=flat-square&labelColor=24292f)](https://github.com/ostendorf-cloud/dashsmith/actions/workflows/check.yaml)
[![Scorecard](https://img.shields.io/ossf-scorecard/github.com/ostendorf-cloud/dashsmith?label=scorecard&style=flat-square&labelColor=24292f&color=00656e)](https://scorecard.dev/viewer/?uri=github.com/ostendorf-cloud/dashsmith)

**[📚 Documentation](docs/01.getting-started/1.first-dashboard.md)** · **[🤝 Contributing](CONTRIBUTING.md)** · **[🔒 Security](SECURITY.md)**

</div>

---

## ✨ What it is

Keep your dashboard in your service repository. Review the queries in YAML and generate the same JSON locally and in CI. For panel options beyond the three supported types, the Grafana Foundation SDK gives you direct access to the schema.

## 📦 Install

Use Go 1.27.5 or later with its binary directory on your path.

```sh
go install github.com/ostendorf-cloud/dashsmith/cmd/dashsmith@main
```

## 🚀 Quick start

Save this as `service.yaml`. Replace the metric names with ones your service exports.

```yaml
uid: example-service
title: Example service
description: Does the example service answer, and how fast?
tags: [example]                       # optional
refresh: 1m                           # optional, default 1m
time_from: now-6h                     # optional, default now-6h
selector_metric: example_build_info   # optional, default up
rows:
  - title: Traffic
    panels:
      - type: timeseries
        title: Requests
        description: Requests per second. A sudden drop to 0 is bad.
        unit: reqps
        queries:
          - expr: sum by (instance) (rate(http_requests_total{job=~"$job", instance=~"$instance"}[$__rate_interval]))
            legend: "{{instance}}"  # optional
        width: 12                     # optional
        height: 8                     # optional
```

```sh
dashsmith build -o dashboards service.yaml
```

The command writes `dashboards/example-service.json`. Use your provisioning tool to load it into Grafana.

## 📚 Documentation

[First dashboard](docs/01.getting-started/1.first-dashboard.md) · [Spec](docs/02.reference/1.spec.md) · [Commands](docs/02.reference/2.commands.md) · [Deutsch](docs/de/01.getting-started/1.first-dashboard.md)
