# Concept of dashsmith

## Purpose

Store a Prometheus dashboard alongside the service it describes. Review changes to queries and panel settings in YAML without editing Grafana JSON by hand.

To justify keeping a separate tool, dashsmith needs an advantage over the existing OpenTofu module and must meet five tests against hand-written Grafana JSON.

1. Agents use at most half the median tokens to create a dashboard. All three builds work in Grafana without repair.
2. Agents use at most half the median tokens to edit it. All three edits work and change only what the author asks for.
3. A person with only the README reads and writes at most a third as many lines without knowing the Grafana schema.
4. Before Grafana, people and agents get the file and location of each wrong metric, wrong unit and typo.
5. At both 1920 and 2560 pixels, dashboards look at least as good and vary less across builds.

## Users

Service developers write queries and describe what a change in a metric means. Operators can use the same dashboard with different Prometheus data sources.

## What it does

### Draft from metrics

`init` drafts editable YAML from one saved or live snapshot. Only exposed series can influence the draft. Authors review the grouping, units and PromQL before building.

### Entwurf aus Metriken

`init` erstellt einen YAML-Entwurf aus einer Datei oder einer aktuellen Abfrage des Metrikendpunkts. Nur die erfassten Zeitreihen fließen ein. Vor dem Build prüfst du Gruppierung, Einheiten und PromQL.

### Build

The local `build` command reads one or more specs. It checks the fields, lays out panels and writes one read-only Grafana dashboard per UID. If a spec is invalid, it writes no files.

### Optional Prometheus alerts

Authors can add alert rules with firing and silent cases to a dashboard. Build writes plain rules and sibling promtool tests. Check compares both files and counts alert queries toward metric coverage. Authors write runbooks. Deployment tools supply the runbook address and handle routing. dashsmith never invokes promtool or deploys rules.

### Check committed dashboards

`check` compares committed bytes with a fresh render in memory. It [parses PromQL](decisions/0002-parse-promql-with-prometheus.md) and compares references across dashboards with one application snapshot. It needs no Prometheus server. A single snapshot cannot establish query results or the labels added during scraping.

### Eingecheckte Dashboards prüfen

`check` erzeugt das JSON im Speicher und vergleicht es mit den Dateien im Repository. Der Befehl prüft PromQL und gleicht die Metriknamen aller Dashboards mit einer Aufnahme der Anwendung ab. Dafür brauchst du keinen Prometheus-Server. Abfrageergebnisse und Labels, die erst beim Abruf hinzukommen, lassen sich so nicht prüfen. Nur bei einer HTTP(S)-URL ruft der Befehl Metriken über das Netz ab.

## What it does not do

- Delivery stays with the provisioning tool that already manages the Grafana instance. dashsmith needs no Grafana credentials.
- No server runs between builds. The build needs only local files and sends no telemetry. Only an explicit HTTP(S) source triggers a request during drafting or checking.
- Log panels need a different query language and data source. The spec covers Prometheus queries only.
- No language model chooses queries. Authors control the expressions that reach Grafana.

## Basics

- The UID identifies a dashboard across builds.
- Rows group related panels on a 24-column grid.
- Variables select the data source, job and instance. Each expression specifies its own label matchers.
- The same spec and dashsmith version produce identical bytes in the [classic schema](decisions/0001-render-with-the-foundation-sdk.md).
