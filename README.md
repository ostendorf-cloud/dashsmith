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

Choose a tag from [Releases](https://github.com/ostendorf-cloud/dashsmith/releases). The examples use tag `v0.1.0`. The version in the checksum filename and command output is `0.1.0`, without the `v`.

With mise active in your shell, pin the release for your user account.

```sh
mise use --global github:ostendorf-cloud/dashsmith@v0.1.0
dashsmith version
```

For a manual install, start in an empty directory. Download one archive, the SHA-256 manifest and its signature bundle from the same release. Choose `dashsmith_<os>_<arch>.tar.gz` for Linux (`linux`) or macOS (`darwin`), or `dashsmith_windows_<arch>.zip` for Windows. Use `amd64` for x86-64 or `arm64` for 64-bit ARM.

This example uses the GitHub CLI on Linux x86-64. Replace the tag, version and archive name together for your system and release.

```sh
gh release download v0.1.0 --repo ostendorf-cloud/dashsmith \
  -p dashsmith_linux_amd64.tar.gz \
  -p dashsmith_0.1.0_checksums.txt \
  -p dashsmith_0.1.0_checksums.txt.sigstore.json
```

Use cosign 3 or later to verify that the release workflow on `main` signed the manifest. Continue only if verification succeeds.

```sh
cosign verify-blob dashsmith_0.1.0_checksums.txt \
  --bundle dashsmith_0.1.0_checksums.txt.sigstore.json \
  --certificate-identity https://github.com/ostendorf-cloud/dashsmith/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Check the archive against the signed manifest. Require `OK` for the exact filename you downloaded. The command skips the other platforms.

```sh
sha256sum --ignore-missing --check dashsmith_0.1.0_checksums.txt
```

To check which workflow built the archive, verify its provenance. A release can lack this attestation because the workflow can publish even if attestation fails.

```sh
gh attestation verify dashsmith_linux_amd64.tar.gz --repo ostendorf-cloud/dashsmith
```

After the signature and checksum pass, extract the archive. On Windows, unzip it and put the directory containing `dashsmith.exe` on `PATH`. On Linux or macOS, use a directory on `PATH` such as `~/.local/bin`. Check that the version matches your release.

```sh
tar -xzf dashsmith_linux_amd64.tar.gz dashsmith
mkdir -p "$HOME/.local/bin"
install -m 755 dashsmith "$HOME/.local/bin/dashsmith"
export PATH="$HOME/.local/bin:$PATH"
dashsmith version
```

## 🧩 Agent skill

Install the CLI separately with mise or a signed archive as described above. In your service repository, keep one `-a` per agent you use.

```sh
npx skills add ostendorf-cloud/dashsmith --skill dashsmith -a claude-code -a codex -a antigravity
```

For Claude Code, you can install the plugin instead.

```sh
claude plugin marketplace add ostendorf-cloud/dashsmith
claude plugin install dashsmith@dashsmith
```

[Install and verify the skill](docs/02.guides/1.agent-skill.md) · [Skill installieren und prüfen](docs/de/02.guides/1.agent-skill.md)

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

## 📝 Draft from metrics

Choose a saved snapshot or a live endpoint. Keep the UID stable and review the new YAML before you build. The [command reference](docs/02.reference/2.commands.md#dashsmith-init) explains how to override the title and filename.

```sh
dashsmith init --uid example-service service.prom
dashsmith init --uid example-service http://localhost:8080/metrics
```

Either command creates `example-service.yaml` and refuses to overwrite it.

### Entwurf aus Metriken

Wähle oben den Befehl für eine Datei oder den für eine URL. Beide legen `example-service.yaml` an und brechen ab, wenn die Datei schon existiert. Behalte die UID bei und prüfe den Entwurf vor dem Build. Die [Befehlsreferenz](docs/de/02.reference/2.commands.md#dashsmith-init) zeigt, wie du Titel und Dateinamen änderst.

## 🔍 Check committed dashboards

Run one of these commands before rebuilding. The [CI guide](docs/01.getting-started/2.check.md) explains how to fix stale JSON, invalid PromQL and differences between queries and exposed metrics. Both commands leave files unchanged. Only the URL example uses the network.

```sh
dashsmith check --metrics service.prom -o dashboards service.yaml
dashsmith check --metrics http://localhost:8080/metrics -o dashboards service.yaml
```

### Eingecheckte Dashboards prüfen

Wähle vor dem Build einen der beiden Befehle. Beide lesen die Dateien, ohne sie zu ändern. Nur mit einer URL ruft dashsmith Metriken über das Netz ab. Die [CI-Anleitung](docs/de/01.getting-started/2.check.md) hilft bei veraltetem JSON, ungültigem PromQL und Abweichungen zwischen Abfragen und erfassten Metriken.

## 📚 Documentation

[First dashboard](docs/01.getting-started/1.first-dashboard.md) · [Spec](docs/02.reference/1.spec.md) · [Commands](docs/02.reference/2.commands.md) · [Deutsch](docs/de/01.getting-started/1.first-dashboard.md)

## Prometheus alerts

Add [rules and test cases](docs/02.reference/1.spec.md#prometheus-alerts) to a dashboard. Keep both generated YAML files alongside the JSON or choose a separate directory. Run the [CI checks](docs/01.getting-started/2.check.md#check-alerts) before rebuilding committed files. To try the recorded example in a fresh directory, run these commands from the repository root.

```sh
task build
d=internal/render/testdata
out=$(mktemp -d)
bin/dashsmith build -o "$out" --alerts-dir "$out/rules" "$d/service.yaml"
bin/dashsmith check --metrics "$d/service.prom" -o "$out" --alerts-dir "$out/rules" "$d/service.yaml"
promtool check rules --lint=all --lint-fatal "$out/rules/example-service.alerts.yaml"
promtool test rules "$out/rules/example-service.alerts.promtool.yaml"
```

Die [Referenz](docs/de/02.reference/1.spec.md#prometheus-alarme) erklärt beide Testfälle. Prüfe die eingecheckten Dateien vor dem Build wie in der [CI-Anleitung](docs/de/01.getting-started/2.check.md#alarme-prüfen).
