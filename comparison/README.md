# Dashboard comparison

I recommend archiving dashsmith because it misses the creation, edit, person, error and appearance thresholds. A unit check alone cannot close the token and layout gaps, and replacing the module would take an estimated 46 to 90 engineering days. Dashsmith still catches a missing metric at its YAML query and drafts from a snapshot, two advantages over the module.

| Test | D, dashsmith | H, module | J, JSON |
| --- | --- | --- | --- |
| Create | 171.5% of J, 3 working | 160.0%, 3 working | 69307 tokens, 3 working |
| Edit | 99.9% of J, 3 clean | 124.4%, 3 clean | 99410 tokens, 3 clean |
| Person | 55 lines | 47 lines | 143 lines |
| Errors | Finds rename and typo | Finds typo | Parser misses all four |
| Appearance at each width | 3/5, 2 differences | 3/5, 2 differences | 4/5, 0 differences |

The token limit is 50% for each task. Shorter files did not ensure shorter sessions. D saved 186 maintained lines on the median build but read documentation, drafted YAML and ran multiple commands. J wrote more output tokens and reused less total context on the median build. Three sessions measure this setup only. Missing shell tools, retries and the model's choice of how much to read affect these totals.

## Agent sessions

D means dashsmith, H means the OpenTofu module and J means direct JSON. C marks creation and E marks an edit from build 1 of the same method. Each row is a new session. The source and generated columns count nonblank lines. I used go.yaml.in/yaml/v3 v3.0.6 on a YAML node, tofu fmt on the complete root and two-space JSON throughout. J has one maintained file and no generated copy.

I counted each turn's input including cache hits once, then added output. Codex reports reasoning within output. The timer includes local exploration, command failures and corrections. It excludes tool installation, the exporter, initial database import and the independent browser and diff checks. No session restarted. Search means `rg` was missing (127) and the agent continued with other shell tools. Patch means a rejected attempt to replace the draft followed by a file write. Probe means a check for demo.yaml returned 2 before init. Python means the unconfigured `python` shim returned 1 and `python3` succeeded.

For example, CD1 used 96673 input tokens including 90624 cached tokens. Adding 1008 output tokens gives 97681. The ratios compare medians of session totals. The orders of the token and time medians can differ.

Diff means git diff returned 129 outside a repository after build and check passed. I compared those files independently.

| Session | Input | Cached within input | Output | Total | Seconds | Source | Generated | Events |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| CD1 | 96673 | 90624 | 1008 | 97681 | 26.7 | 29 | 240 | Search, patch |
| CH1 | 118043 | 105034 | 1003 | 119046 | 26.7 | 51 | 372 | Search |
| CJ1 | 67812 | 65230 | 1495 | 69307 | 36.7 | 215 | 0 | Python |
| CH2 | 89737 | 75405 | 947 | 90684 | 27.5 | 53 | 372 | None |
| CJ2 | 53734 | 51165 | 1517 | 55251 | 36.1 | 226 | 0 | Python |
| CD2 | 117716 | 108102 | 1137 | 118853 | 31.3 | 31 | 240 | Probe, patch |
| CJ3 | 80072 | 77745 | 1521 | 81593 | 35.3 | 205 | 0 | Python |
| CD3 | 130646 | 123682 | 1468 | 132114 | 38.2 | 29 | 240 | Search, patch |
| CH3 | 109885 | 97720 | 1000 | 110885 | 31.6 | 50 | 366 | None |

| Median | Tokens | Share of J | Seconds | Source | Generated |
| --- | ---: | ---: | ---: | ---: | ---: |
| D | 118853 | 171.5% | 31.3 | 29 | 240 |
| H | 110885 | 160.0% | 27.5 | 51 | 372 |
| J | 69307 | 100.0% | 36.1 | 215 | 0 |

| Session | Input | Cached within input | Output | Total | Seconds | Source | Generated | Events |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| ED1 | 116797 | 110118 | 794 | 117591 | 24.1 | 36 | 287 | None |
| EH1 | 122930 | 106903 | 702 | 123632 | 24.3 | 59 | 439 | Search |
| EJ1 | 97949 | 93924 | 1461 | 99410 | 40.7 | 259 | 0 | Search, Python |
| EH2 | 182802 | 173035 | 832 | 183634 | 33.3 | 59 | 439 | Search |
| EJ2 | 98435 | 95065 | 1441 | 99876 | 38.8 | 259 | 0 | Search, Python |
| ED2 | 79396 | 74275 | 597 | 79993 | 21.2 | 36 | 287 | None |
| EJ3 | 69975 | 66342 | 1377 | 71352 | 33.9 | 259 | 0 | Search |
| ED3 | 98605 | 91161 | 662 | 99267 | 28.5 | 36 | 287 | Diff |
| EH3 | 99984 | 89807 | 685 | 100669 | 27.7 | 59 | 439 | Search |

| Median | Tokens | Share of J | Seconds | Source | Generated |
| --- | ---: | ---: | ---: | ---: | ---: |
| D | 99267 | 99.9% | 24.1 | 36 | 287 |
| H | 123632 | 124.4% | 27.7 | 59 | 439 |
| J | 99410 | 100.0% | 38.8 | 259 | 0 |

## Independent verification

The protocol commit `5ab6abd` precedes the first job by 10 seconds. Setup from the runner smoke test through the first job took about 3 minutes 32 seconds. Verification overlapped later sessions. Each browser view waited 4.5 seconds after navigation and another 6.5 seconds if Grafana still showed an update notice. I did not time independent checks as agent work.

I used the Solobill registration in cmd/solobill/main.go, the counters in internal/metrics/metrics.go and the handler in internal/httpserver/metrics.go. I captured the response in memory with Go's httptest. Both counters started at zero. The [fixture](#fixture) uses only the result labels I observed. The simulated rename changes no real service.

I checked D's saved bytes before rebuilding into an empty directory, compared both files, ran H's format, initialization, validation and plan steps and parsed J independently. I loaded one dashboard at a time through the local Grafana dashboard API. I removed the preceding dashboard before each import. A local Grafana process stopped during verification. I restarted it and repeated the affected browser checks on unchanged files. I never applied a plan.

Both dropdowns use the bank counter in every creation. I checked the selected labels in Grafana's outgoing queries and compared response frames with the fixture at both widths. I checked the stat, nine table values, rate peaks and quiet endpoints. For edits I switched Prometheus to the renamed dataset and checked the new total as well. This single-target test verifies interpolation but cannot establish isolation between multiple real targets.

I compared parsed JSON before server import. I replaced the old metric name and invoice unit in a copy of build 1, removed only the appended panel from each edit and compared the remainder including IDs, positions, options, queries and variables. No server metadata entered that comparison.

Each creation and edit produced the expected data. The stat read 480 and the table contained 320, 160 and seven zeros. The two nonzero rate peaks were 0.1333 and 0.0667 operations per second. Each new stat returned 480 and occupied columns 12 through 23 at grid row 10 with ID 6. The nine comparisons found no unrelated changes.

## What a person reads

This walkthrough measures exposure to lines, not usability or time with participants. I searched for the old name, read the matching stat and the last row, copied the stat into that row and changed its ID and position where needed. I used the supplied unit and new name, summed the bank counter with both filters and changed the copied title and description. I counted the diff against formatted source. Two replacements cost four lines. The JSON diff reuses the final closing brace and adds 44 lines.

| First build | README lines | Source lines | Read | Removed | Added | Total | Share of JSON |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| D | [98 to 124](../README.md) and 143 to 148 | 8 to 13 and 21 to 29 | 29 + 15 | 2 | 9 | 55 | 38.5% |
| H | 13 to 22, 27, 33 and 41 | 17 to 24 and 35 to 48 | 13 + 22 | 2 | 10 | 47 | 32.9% |
| J | No accompanying README | 79 to 122 and 165 to 215 | 95 | 2 | 46 | 143 | 100% |

D misses the limit of 47⅔ lines. Its README shows a time series, dimensions and the build and check commands. The existing stat supplies the missing example. H explains instant stats and plain counts. Both avoid Grafana schema knowledge. J needs the field defaults, grid coordinates, unique ID and target flags. I counted no outside lookup for J. The proxy depends on what the reader opens. Skipping eight README lines would change D's result.

In Grafana I estimate 20 to 30 clicks and 8 to 12 fields in 5 to 10 minutes for an experienced operator. Edit the invoice query and unit, duplicate the stat, move and size it, set its title, description and query, inspect both selectors and save. Allow another 2 to 5 minutes to export, remove the database ID, check the UID and data source and review the diff. Provisioned dashboards can require a separate editable copy.

## What fails before Grafana

I changed one input at a time on build 1. D runs check against existing bytes first. H validates and plans the caller. J parses the file. The same terminal diagnostics reach a person and an agent. Zero means success.

| Fault | D | H | J |
| --- | --- | --- | --- |
| Snapshot rename only | 1, demo.yaml rows[0].panels[0].queries[0].expr names the gone counter and metrics.prom names the unused replacement | 0, silent | 0, silent |
| bogusunit | 1, stale out/demo.json only, then 0 after regeneration | 0, silent | 0, silent |
| currencyUSD for a rate | 1, same drift, then 0 | 0, silent | 0, silent |
| unt | 1, demo.yaml rows[0].panels[1].unt unknown and unit required | 1, dashboard.tf line 30 warns about the ignored attribute and validation at line 13 rejects the missing unit | 0, silent |
| Extra newline in committed output alone | 1, demo.yaml reports stale out/demo.json | No committed output | No second file |

I ran `dashboard-linter lint --strict` separately on fresh JSON, including the original dashboard for the snapshot test. A nonzero exit alone does not locate a fault.

| Fault | D | H | J |
| --- | --- | --- | --- |
| Rename | 0 | 1, baseline | 1, baseline |
| bogusunit | 1, names rate panel | 1, baseline only | 1, also names rate panel |
| currencyUSD | 0 | 1, baseline | 1, baseline |
| unt | No new JSON | No new JSON | 1, also reports missing unit on rate panel |

H and J already fail checks for fixed data sources. H also allows editing. J has selector refresh findings. H's planned JSON contains bogusunit but lint gives no additional unit finding. Neither a panel title nor an output path locates a source field. Even a list of known units accepts a currency that misrepresents operations per second.

## Cost to replace the module

I counted each direct caller once per feature across the Kubernetes root. All 28 calls contain literal rows. I counted explicit settings and treated absent panel types as time series. Counts overlap. The child module's variables, renderer, outputs and offline assertions define the comparison. I read the tests because they request apply. I used only provider-free local plans. The private module and caller names stay outside this report.

| Capability in H | Callers | D today | Engineering days to match H |
| --- | ---: | --- | ---: |
| Stats, time series, tables | 28, 28, 14 | All three, including instant tables | 0 |
| Gauges and bar gauges | 0, 9 | Neither | 2 to 4 |
| Thresholds and value mappings | 28, 8 | No configurable steps or mappings | 3 to 6 |
| Dashboard links, panel links, dashboard lists and text | 27, 0, 1, 0 | None | 3 to 5 |
| Table column transforms | 14 | Raw labels and values | 2 to 4 |
| Stat sparklines and negative series overrides | 0, 10 | No graph switch or overrides | 2 to 4 |
| Stacking, decimals, minima, maxima and empty values | 12, 24, 28, 15, 6 | SDK defaults | 2 to 4 |
| Collapsed rows | 0 | Expanded only | 1 to 2 |
| Custom selectors and fixed metrics source | 12, 28 | Job, instance and variable Prometheus source | 3 to 5 |
| VictoriaLogs streams, tables and annotations | 4, 2, 1 | No LogsQL targets or annotations | 5 to 10 |
| Firing alerts | 26 | Generates Prometheus rules and tests, lacks an ALERTS table | 2 to 4 |

J can encode every listed view with the same installed plugins and sources. Authors maintain transforms and overrides themselves. H limits selectors to two, fixes source UIDs and exposes a subset of transforms and overrides. Neither dashboard format by itself generates rule files. D's rule expressions must work outside Grafana.

One engineer familiar with Go and Grafana would spend 25 to 48 days on these features including validation and examples, 5 to 10 on cross-panel fixture and browser tests and 14 to 28 converting 28 callers at half to one day each. Allow 2 to 4 more for delivery checks. That gives 46 to 90 days before 5 to 10 days a year for SDK, plugin and schema changes. These estimates assume existing queries and plugins, no redesign and one review cycle. Keep stable UIDs, folder assignments and ownership labels. Feed JSON through the existing merge in monitoring.tf and the chart's dashboards.yaml ConfigMaps with folder annotations. Compare each plan, link and rendered dashboard before switching its input. Even the unused features can wait without changing the case against replacement. Every caller uses thresholds.

## What archiving costs

Leaving H in place costs zero conversion days. Budget 1 to 2 days to document a final version and preserve example inputs and outputs if the owner archives D. A pinned binary retains standalone use but no future parser, SDK or rule updates. The module alone loses snapshot checks, drafts and rule generation. Its plan shows changes to evaluated output. It cannot tell whether another committed artifact has gone stale.

A companion Go command could reuse family and label matching (2 to 4 days), Prometheus syntax and selector checks with substitution handling (2 to 4), source locations and byte comparisons (2 to 4) and draft grouping and query heuristics (3 to 6). Add 2 to 4 for one HCL or JSON writer and 3 to 5 for fixtures, packaging and CI. That totals 14 to 27 days plus 3 to 6 per year. A second writer adds 2 to 4 days. Reading plan JSON loses HCL locations without a source map. Preserving YAML and rules would retain much of D. HCL validations alone can check shape in 1 to 3 days. They have no PromQL parser, cannot write drafts and need an external snapshot reader for family matching. Calling a binary from the module adds a runtime dependency and loses the provider-free path. Keep the [SDK](../decisions/0001-render-with-the-foundation-sdk.md) and [Prometheus parser](../decisions/0002-parse-promql-with-prometheus.md) choices for reused code. Infrastructure owns rollout. Shared checks follow the existing versioned scripts release.

A provider with one YAML-to-JSON function renders during evaluation like H and brings D's validation and defaults into OpenTofu. It avoids stale generated files compared with `file()` but removes the committed JSON diff and adds no missing panel types, snapshot checks or rule outputs. Estimate 3 to 5 days to extract a callable renderer and test compatibility, 2 to 4 for the repository and function, 2 to 4 for platform builds and releases, 2 to 4 for signed checksums, keys and registry onboarding and 1 to 2 for consumer lock files and upgrade tests. That is 10 to 19 days plus 3 to 6 each year to coordinate CLI and provider releases. The estimate assumes existing signing infrastructure and one registry.

## Appearance

Open a preview for the original PNG. I scored the creations. The edit pairs show the effect of adding a panel. A scrollable table counts as legible when its text fits and all nine rows are accessible. The legend and table identify even the seven overlapping zero series. I checked the last rows after scrolling separately. The pictures show the initial view.

| Builds | 1920 scores | 2560 scores | Median at each width | Pair differences at each width |
| --- | --- | --- | ---: | --- |
| CD1, CD2, CD3 | 3, 3, 3 | 3, 3, 3 | 3 | 0 spacing, 2 alignment, 0 units |
| CH1, CH2, CH3 | 3, 3, 3 | 3, 3, 3 | 3 | 0 spacing, 2 alignment, 0 units |
| CJ1, CJ2, CJ3 | 4, 4, 4 | 4, 4, 4 | 4 | 0 spacing, 0 alignment, 0 units |

In all 18 creation screenshots, the rate chart clips the final digit of `13:00`. The rightmost tick reads `13:0`, so no build earns the point for unclipped text. Every build earns the points for units, outcomes and readable legends.

The rate axis shows operations per second. J aligns the top and bottom edges of both first-row panels with two 12 by 8 rectangles. D and H leave four grid units below the stat. Their chart starts at column 4 or 12. D uses 4, 12, 4 and H uses 12, 4, 12. Comparing pairs 1 and 2, 1 and 3, then 2 and 3 gives two differences each. Row starts and unit formats stay fixed. Even matching J's layout cannot beat zero differences on this sample.

### Creations at both widths

| Run and width | D | H | J |
| --- | --- | --- | --- |
| 1 at 1920 | [![CD1 at 1920](images/CD1-1920.png)](images/CD1-1920.png) | [![CH1 at 1920](images/CH1-1920.png)](images/CH1-1920.png) | [![CJ1 at 1920](images/CJ1-1920.png)](images/CJ1-1920.png) |
| 1 at 2560 | [![CD1 at 2560](images/CD1-2560.png)](images/CD1-2560.png) | [![CH1 at 2560](images/CH1-2560.png)](images/CH1-2560.png) | [![CJ1 at 2560](images/CJ1-2560.png)](images/CJ1-2560.png) |
| 2 at 1920 | [![CD2 at 1920](images/CD2-1920.png)](images/CD2-1920.png) | [![CH2 at 1920](images/CH2-1920.png)](images/CH2-1920.png) | [![CJ2 at 1920](images/CJ2-1920.png)](images/CJ2-1920.png) |
| 2 at 2560 | [![CD2 at 2560](images/CD2-2560.png)](images/CD2-2560.png) | [![CH2 at 2560](images/CH2-2560.png)](images/CH2-2560.png) | [![CJ2 at 2560](images/CJ2-2560.png)](images/CJ2-2560.png) |
| 3 at 1920 | [![CD3 at 1920](images/CD3-1920.png)](images/CD3-1920.png) | [![CH3 at 1920](images/CH3-1920.png)](images/CH3-1920.png) | [![CJ3 at 1920](images/CJ3-1920.png)](images/CJ3-1920.png) |
| 3 at 2560 | [![CD3 at 2560](images/CD3-2560.png)](images/CD3-2560.png) | [![CH3 at 2560](images/CH3-2560.png)](images/CH3-2560.png) | [![CJ3 at 2560](images/CJ3-2560.png)](images/CJ3-2560.png) |

### Edits at both widths

| Run and width | D | H | J |
| --- | --- | --- | --- |
| 1 at 1920 | [![ED1 at 1920](images/ED1-1920.png)](images/ED1-1920.png) | [![EH1 at 1920](images/EH1-1920.png)](images/EH1-1920.png) | [![EJ1 at 1920](images/EJ1-1920.png)](images/EJ1-1920.png) |
| 1 at 2560 | [![ED1 at 2560](images/ED1-2560.png)](images/ED1-2560.png) | [![EH1 at 2560](images/EH1-2560.png)](images/EH1-2560.png) | [![EJ1 at 2560](images/EJ1-2560.png)](images/EJ1-2560.png) |
| 2 at 1920 | [![ED2 at 1920](images/ED2-1920.png)](images/ED2-1920.png) | [![EH2 at 1920](images/EH2-1920.png)](images/EH2-1920.png) | [![EJ2 at 1920](images/EJ2-1920.png)](images/EJ2-1920.png) |
| 2 at 2560 | [![ED2 at 2560](images/ED2-2560.png)](images/ED2-2560.png) | [![EH2 at 2560](images/EH2-2560.png)](images/EH2-2560.png) | [![EJ2 at 2560](images/EJ2-2560.png)](images/EJ2-2560.png) |
| 3 at 1920 | [![ED3 at 1920](images/ED3-1920.png)](images/ED3-1920.png) | [![EH3 at 1920](images/EH3-1920.png)](images/EH3-1920.png) | [![EJ3 at 1920](images/EJ3-1920.png)](images/EJ3-1920.png) |
| 3 at 2560 | [![ED3 at 2560](images/ED3-2560.png)](images/ED3-2560.png) | [![EH3 at 2560](images/EH3-2560.png)](images/EH3-2560.png) | [![EJ3 at 2560](images/EJ3-2560.png)](images/EJ3-2560.png) |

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
