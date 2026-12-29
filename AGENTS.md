# dashsmith

The skills apply and are not repeated here.

Ask the user by the skill `ask-user`: through the question tool, not as text at the end of a message. A run without a person returns the question and does not guess.

dashsmith turns YAML specs into Grafana dashboards for Prometheus. See `CONCEPT.md` for its scope.

## Layout

`cmd/dashsmith` passes the version and streams to `internal/cli`. The CLI checks all inputs before writing files. `internal/spec` loads YAML and applies defaults. `internal/metrics` reads snapshots and associates exposed series with families. `internal/draft` maps them to specs and validates the YAML with `spec.Load`. `internal/check` compares rendered bytes and checks PromQL against one snapshot. Only `internal/render` imports the Grafana SDK.

## Commands

- `task build` writes `bin/dashsmith`.
- `bin/dashsmith init --uid example-service internal/draft/testdata/service.prom` creates a new YAML spec.
- `go test ./internal/draft -update` refreshes the golden specs. Review them and run `task check:dashboards` and `task check`.
- `bin/dashsmith check --metrics service.prom -o dashboards service.yaml` reads committed JSON and alert YAML before a rebuild.
- `task fmt` formats Go and Python.
- `go test ./internal/render -update` replaces the golden JSON and both alert files. Review the diff, then run `task check:dashboards` and `task check`.

## Components

Keep alert expressions free of Grafana substitutions. Run `task check:alert-rules` and `task check:alert-tests` on the generated fixtures. Leave alerts out of init drafts.

`ignored_metrics` and `external_metrics` affect only checks. Leave them out of drafts and rendered JSON.

For a new panel type or spec key, change validation and defaults in `internal/spec`, rendering in `internal/render`, and the fixture in `internal/render/testdata`. Update both reference pages for the spec in `docs/02.reference` and `docs/de/02.reference`. The command tests compare the tables with panel types and flags for build, init and check.

Update `skills/dashsmith/SKILL.md` when a command, flag or spec key changes how people use dashsmith. Keep the examples and plugin metadata covered by `internal/cli/skill_test.go`. Use `feat` or `fix` for skill changes so release-me publishes them.
