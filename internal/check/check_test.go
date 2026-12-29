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
