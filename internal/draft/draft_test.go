// SPDX-License-Identifier: Apache-2.0

package draft

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

var update = flag.Bool("update", false, "replace draft golden specs")

func TestGolden(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ file, uid string }{{"service.prom", "example-service"}, {"shop.om", "shop"}, {"reserved.prom", "reserved"}} {
		t.Run(tc.file, func(t *testing.T) {
			path := "testdata/" + tc.file
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var headers, series []string
			var eof string
			for line := range strings.Lines(string(b)) {
				switch {
				case strings.HasPrefix(line, "# EOF"):
					eof = line
				case strings.HasPrefix(line, "#"):
					headers = append(headers, line)
				default:
					series = append(series, line)
				}
			}
			slices.Reverse(series)
			reordered := strings.Join(headers, "") + strings.Join(series, "") + eof
			golden := path + ".yaml"
			for i, input := range []string{string(b), string(b), reordered} {
				got, warnings, err := generate(t, tc.uid, input)
				if strings.Contains(string(got), "ignored_metrics:") || strings.Contains(string(got), "external_metrics:") {
					t.Fatal("draft includes check exceptions")
				}
				if err != nil || len(warnings) > 0 {
					t.Fatal(err, warnings)
				}
				if _, err := spec.Load(golden, got); err != nil {
					t.Fatal(err)
				}
				if i == 0 && *update {
					if err := os.WriteFile(golden, got, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatal(err)
				}
				if diff := cmp.Diff(string(want), string(got)); diff != "" {
					t.Error(diff)
				}
			}
		})
	}
}

func generate(t *testing.T, uid, input string) ([]byte, []string, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "metrics")
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	fs, err := metrics.Read(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	return YAML(uid, "", fs)
}

func TestSelector(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ input, want string }{
		{"go_goroutines 1\ntarget_info 1\n", "up"},
		{"z_build_info 1\na_build_info 1\na 1\n", "a_build_info"},
		{"# TYPE a summary\na_sum 1\na_count 1\nz 1\n", "a_count"},
		{"# TYPE a histogram\na_created 1\nb 1\n", "b"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			b, _, err := generate(t, "demo", tc.input)
			if err != nil {
				t.Fatal(err)
			}
			d, err := spec.Load("draft", b)
			if err != nil || d.SelectorMetric != tc.want {
				t.Fatal(d, err)
			}
		})
	}
}

func TestSplits(t *testing.T) {
	t.Parallel()
	var input strings.Builder
	for i := range 11 {
		fmt.Fprintf(&input, "x_total{a=\"%d\",b=\"%d\",le=\"2\",quantile=\"1\",otel_scope_id=\"x\",job=\"svc\"} %d\n", i%10, i, i)
	}
	b, _, err := generate(t, "demo", input.String())
	if err != nil || !strings.Contains(string(b), "sum by (instance, a, job)") {
		t.Fatal(string(b), err)
	}
}

func TestSkipped(t *testing.T) {
	t.Parallel()
	b, warnings, err := generate(t, "demo", "# TYPE z summary\nz_sum 1\n# TYPE a_total gauge\na_total 1\n# TYPE h histogram\nh_count 1\ngo_threads 1\n")
	if err == nil || !strings.Contains(err.Error(), "no usable panels") || b != nil {
		t.Fatal(string(b), err)
	}
	if diff := cmp.Diff([]string{"skip a_total: gauge ends in _total", "skip h: missing histogram buckets", "skip z: missing quantiles or summary sum and count"}, warnings); diff != "" {
		t.Error(diff)
	}
}

func TestIncompleteHistogram(t *testing.T) {
	t.Parallel()
	for _, buckets := range []string{
		`h_bucket{le="1"} 1`,
		`h_bucket{le="+Inf"} 1`,
		"h_bucket{le=\"1\"} 1\nh_bucket{le=\"2\"} 2",
	} {
		h := "# TYPE h histogram\n" + buckets + "\n"
		for _, other := range []string{"", "working 1\n"} {
			b, warnings, err := generate(t, "demo", h+other)
			if len(warnings) != 1 || !strings.Contains(warnings[0], "skip h:") || strings.Contains(string(b), "histogram_quantile") {
				t.Fatal(string(b), warnings)
			}
			if other == "" {
				if err == nil || b != nil {
					t.Fatal("expected no usable panels")
				}
			} else if err != nil || !strings.Contains(string(b), "working{") {
				t.Fatal(string(b), err)
			}
		}
	}
}

func TestMismatchedComponents(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, input, warning string }{
		{"histogram", `# TYPE h histogram
h_bucket{method="GET",le="1"} 1
h_bucket{method="POST",le="+Inf"} 1
`, "skip h: expected a finite histogram bound and +Inf"},
		{"summary", `# TYPE s summary
s_sum{route="a"} 1
s_count{route="b"} 1
`, "skip s: missing quantiles or summary sum and count"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, warnings, err := generate(t, "demo", tc.input)
			if err == nil || !strings.Contains(err.Error(), "no usable panels") || b != nil || !cmp.Equal(warnings, []string{tc.warning}) {
				t.Fatal(string(b), warnings, err)
			}
			b, warnings, err = generate(t, "demo", tc.input+"working 1\n")
			if err != nil || !cmp.Equal(warnings, []string{tc.warning}) {
				t.Fatal(string(b), warnings, err)
			}
			d, err := spec.Load("draft", b)
			if err != nil || len(d.Rows) != 1 || d.Rows[0].Title != "Working" {
				t.Fatal(string(b), err)
			}
		})
	}
}
