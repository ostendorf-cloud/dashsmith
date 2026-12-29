// SPDX-License-Identifier: Apache-2.0

package check_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/dashsmith/internal/check"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

func dashboard(uid, selector, expr string) check.Input {
	return check.Input{Path: uid + ".yaml", JSON: []byte("{}"), Spec: spec.Dashboard{UID: uid, SelectorMetric: selector, Rows: []spec.Row{{Panels: []spec.Panel{{Queries: []spec.Query{{Expr: expr}}}}}}}}
}

func run(t *testing.T, snapshot string, inputs ...check.Input) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "metrics")
	if err := os.WriteFile(source, []byte(snapshot), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, in := range inputs {
		if err := os.WriteFile(filepath.Join(dir, in.Spec.UID+".json"), in.JSON, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := check.Run(t.Context(), dir, source, inputs); err != nil {
		return err.Error()
	}
	return ""
}

func TestSelectors(t *testing.T) {
	t.Parallel()
	const hist = "# TYPE h histogram\nh_bucket{le=\"+Inf\"} 2\nh_count 2\nh_sum 3\n"
	const summary = "# TYPE s summary\ns_count 2\ns_sum 3\ns{quantile=\"0.5\"} 1\n"
	const samples = "a 1\nb 2\nc 3\n"
	for _, tc := range []struct{ name, snapshot, expr, want string }{
		{"bucket", hist, "h_bucket", ""},
		{"count", hist, "h_count", ""},
		{"sum", hist, "h_sum", ""},
		{"summary count", summary, "s_count", ""},
		{"summary sum", summary, "s_sum", ""},
		{"quantile", summary, "s", ""},
		{"suffix", "h 1\nh_count 2\n", "h", "not shown: h_count"},
		{"counter", "# TYPE x counter\nx_total 2\n# EOF\n", "x_total", ""},
		{"canonical", "# TYPE x counter\nx_total 2\n# EOF\n", "up", "not shown: x_total"},
		{"nested", hist, `max_over_time(rate(h_bucket{job=~"$job",instance=~"$instance"}[${__rate_interval}])[$__range:$__interval])`, ""},
		{"numbers", "", `up * $__interval_ms / ${__range_s} + $__rate_interval_ms + ${__range_ms}`, ""},
		{"capture", samples, `label_replace({job="test"}, "dst", "$1", "src", "(.*)")`, ""},
		{"equality", hist, `{__name__="h_count"}`, ""},
		{"compatible name matchers", hist, `{__name__="h_count",__name__=~"h_.*",__name__!="h_sum"}`, ""},
		{"regex", samples, `{__name__=~"a|b|c",__name__!="b",job="absent"}`, "not shown: b"},
		{"negative", samples, `{__name__!~"a|b",job="test"} or a or b`, ""},
		{"no match", "", `{__name__=~"scrape_.+"}`, "gone: {"},
		{"fixed missing", "", `{__name__="missing"}`, "gone: missing"},
		{"builtins", "", "up or scrape_duration_seconds or ALERTS or ALERTS_FOR_STATE or app:rate", ""},
		{"unknown", "", "up > $threshold", "invalid PromQL"},
		{"partial", "", "up > $__range_s_extra", "invalid PromQL"},
		{"syntax", "", "sum(", "invalid PromQL"},
		{"type", "", "rate(x_total)", "invalid PromQL"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := run(t, tc.snapshot, dashboard("a", "up", tc.expr))
			if (tc.want == "") != (got == "") || !strings.Contains(got, tc.want) || strings.Contains(got, "\n") {
				t.Fatalf("want %q, got %q", tc.want, got)
			}
		})
	}
}

func TestConflictingMetricNameMatchers(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name     string
		expr     string
		snapshot string
		external []string
	}{
		{name: "present name first", expr: `{__name__="requests_total",__name__="missing"}`, snapshot: "requests_total 1\n"},
		{name: "missing name first", expr: `{__name__="missing",__name__="requests_total"}`, snapshot: "requests_total 1\n"},
		{name: "negative matcher", expr: `{__name__="requests_total",__name__!="requests_total"}`, snapshot: "requests_total 1\n"},
		{name: "built-in exemption", expr: `{__name__="up",__name__!~"up"}`},
		{name: "external exemption", expr: `{__name__="external_total",__name__!="external_total"}`, external: []string{"external_*"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := dashboard("a", "scrape_duration_seconds", tc.expr)
			in.Spec.ExternalMetrics = tc.external
			got := strings.Split(run(t, tc.snapshot, in), "\n")
			if !strings.HasPrefix(got[0], "a.yaml: rows[0].panels[0].queries[0].expr: gone: {") {
				t.Fatalf("want gone selector, got %q", got)
			}
			if tc.snapshot == "" {
				if len(got) != 1 {
					t.Fatalf("want only gone selector, got %q", got)
				}
			} else if len(got) != 2 || !strings.HasSuffix(got[1], ": not shown: requests_total") {
				t.Fatalf("want gone selector and uncovered requests_total, got %q", got)
			}
		})
	}
}

func TestScopes(t *testing.T) {
	t.Parallel()
	a := dashboard("a", "info", "requests or foreign or proxy_")
	a.Spec.ExternalMetrics = []string{"foreign", "proxy_*", "unused", "extra"}
	a.Spec.IgnoredMetrics = []string{"go_*", "other", "unused", "missing"}
	b := dashboard("b", "missing", "errors or foreign or xproxy_a")
	b.Spec.IgnoredMetrics = []string{"process_*"}
	got := run(t, "info 1\nrequests 1\nerrors 1\ngo_a 1\nprocess_b 1\nother 1\nextra 1\n", a, b)
	lines := strings.Split(got, "\n")
	want := []string{"b.yaml: selector_metric: gone: missing", "gone: foreign", "gone: xproxy_a", "not shown: extra"}
	if len(lines) != len(want) {
		t.Fatal(got)
	}
	for i, s := range want {
		if !strings.HasSuffix(lines[i], s) {
			t.Fatal(got)
		}
	}
}

func TestAlertCoverage(t *testing.T) {
	in := dashboard("api", "up", "requests")
	in.Spec.ExternalMetrics = []string{"kube_*"}
	in.Spec.IgnoredMetrics = []string{"unused"}
	in.Spec.Alerts = []spec.Alert{{Name: "Overload", Expr: "depth + up + job:errors:rate5m + kube_replicas"}}
	const samples = "depth 2\nrequests 3\nunused 4\n"
	if got := run(t, samples, in); got != "" {
		t.Fatal(got)
	}
	other := dashboard("other", "up", "up")
	other.Spec.Alerts = []spec.Alert{{Name: "Missing", Expr: "kube_replicas"}, {Name: "Invalid", Expr: "rate(depth[$__rate_interval])"}}
	got := run(t, samples, in, other)
	for _, want := range []string{"other.yaml: alerts[0].expr (Missing): gone: kube_replicas", "other.yaml: alerts[1].expr (Invalid): invalid PromQL"} {
		if !strings.Contains(got, want) {
			t.Error(got)
		}
	}
}
