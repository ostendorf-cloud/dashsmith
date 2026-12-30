# Dashboard comparison

## Frozen protocol

Use dashsmith 1726c7d (includes 6795097 and alert rules), Solobill 49f0725 and the existing module at revision 876a29c0. Build with `task build`. Use OpenTofu 1.13.11, Grafana OSS 11.6.1, Prometheus and promtool 3.17.0, dashboard-linter 0.5.2 and Chrome Headless Shell 131.0.6778.204 with Playwright 1.51.0. Keep setup and verification outside the timer.

### Fixture

Register Solobill counters on the telemetry meter provider. Request /metrics from the metrics handler locally. Keep only the two families below with their HELP and TYPE lines and zero samples in metrics.prom. The bank results in exporter order are application_unreadable, bank_data_unreadable, bank_rate_limited, bank_unavailable, consent_expired, consent_renewed, consent_revoked, internal and succeeded.

Use no randomness (seed 0). At 15 second ticks i from −40 through 244 relative to December 1, 2026 at 12:00 UTC, set n to max(0, min(i, 200) minus 40). Invoices equal 3n, succeeded equals 2n, internal equals n and other results stay zero. Add only scrape labels job=demo and instance=sample. Import OpenMetrics with `promtool tsdb create-blocks-from openmetrics`. Use a separate database with the renamed metric for edits. Set the default Prometheus source to UID metrics with a 15 second interval. View 12:00 through 13:00 UTC on that date at 100% zoom, dark theme, scale 1, height 1200 and widths 1920 and 2560 in kiosk mode. Select demo and sample. Expect 480 invoices, 320 successes, 160 internal errors and 480 total syncs. Busy rates are 2/15 and 1/15 per second. Both ends are quiet.

### Sessions

Run Codex CLI 0.179.0 with gpt-6-sol, low reasoning, ephemeral JSON mode and workspace-write. Mount one fresh job at a time with bubblewrap. Hide the repository, other runs and local skills. Allow shell and file edits. Provide only the snapshot, method references and for edits the first functioning source for that method. If none works, prepare and disclose a fresh equivalent source. Run creation in order D H J, H J D, J D H and repeat for edits. Each job has 300 seconds from invocation to exit including tools. Allow corrections within a session. Never restart a measured session. Keep errors and timeouts. Missing usage or evidence prevents a pass.

Join the following common prompt, one method line and one task paragraph with newlines. D gets README.md, docs/02.reference and skills/dashsmith. H gets the local child module including its README and tests. J gets no wrapper or example. All get the same Grafana version and task details.

```text
Work only here with local files and shell. No network, other sessions, delegation or external references. Do not apply or access state. Use metrics.prom. Target Grafana 11.6.1 classic with default Prometheus UID metrics. Write the artifact, verify locally and reply briefly.
```

```text
Use dashsmith init (creation only), build and check. Maintain demo.yaml. See README.md, docs/02.reference and skills/dashsmith/SKILL.md. Build into out.
Use a provider-free OpenTofu root dashboard.tf calling ./module with folder Demo and root output json. See module/. Run tofu fmt, init -backend=false, validate and plan.
Author demo.json directly in classic Grafana JSON. Verify with Python json.tool.
```

```text
Create UID demo titled Activity. Use job and instance dropdowns from the bank counter and filter all queries by both with regex. Use two expanded rows. Activity has an invoice counter total stat (short unit) and a bank sync rate time series per second by result (ops unit, $__rate_interval, result legend). Outcomes has a table of current bank counter totals by result (none unit). Use instant totals, no increase. Give rows, panels and dashboard meaningful titles and panels and dashboard descriptions. Keep the table wide enough to append another panel alongside it (12 columns each).
```

```text
Edit only these things. Rename solobill_invoices_issued_total to solobill_invoices_sent_total everywhere as simulated in metrics.prom. Change the invoice stat unit from short to none. Append a 12-column stat to the last row showing the current total bank syncs across all results, with title, description, none unit and the same job and instance filters. Preserve all existing layout, IDs and other settings.
```

### Measurement

Count turn input once (cached tokens are a subset) plus output. Report medians over three sessions and divide by the matching J median. Record failed commands and corrections. Count nonblank lines after YAML formatting with Go yaml.v3 default indentation, tofu fmt or two-space JSON. Count the caller and output declaration. Separate generated dashboard JSON. Walk through the edit with each README alone and count distinct nonblank lines read plus deleted and added lines. Note missing schema knowledge. Estimate browser work separately.

Check existing bytes before rebuilding. Extract H from `tofu show -json` on a local plan. Parse J. For each first working source test snapshot rename alone, invalid rate unit bogusunit, rate unit currencyUSD and rate field typo unt separately. Record native diagnostics and strict lint on available JSON separately. Test stale output alone.

Load each result independently. Check selectors, Prometheus responses, visible values, units and errors. Compare edits by panel ID and full JSON after accounting for the three requested changes. Ignore only server-assigned dashboard id and version. Require all three working builds and all three clean edits and at most half the J median for each task. Require at most one third of J lines and no schema lookup for the person proxy. Require file and location for every fault before Grafana.

Score each creation at each width with one point each for unclipped text, clear units, distinct outcomes, aligned panels and readable legends. Score failed renders zero. Count pairwise differences across the three builds in each of row spacing, panel alignment and unit formatting (0 to 9 per width). Require at least the J median score and strictly fewer differences at each width. Apply all five tests in [Purpose](../CONCEPT.md#purpose) and assess the independent advantage over H.
