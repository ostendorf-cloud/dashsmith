// SPDX-License-Identifier: Apache-2.0

package render_test

import (
	"flag"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/dashsmith/internal/render"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func TestRender(t *testing.T) {
	const input = "testdata/service.yaml"
	const golden = "testdata/service.json"
	data, err := os.ReadFile(input)
	if err != nil {
		t.Fatal(err)
	}
	d, err := spec.Load(input, data)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if i == 1 {
			d.IgnoredMetrics, d.ExternalMetrics = nil, nil
		}
		got, err := render.Render(d)
		if err != nil {
			t.Fatal(err)
		}
		rules, cases, err := render.Alerts(d)
		if err != nil {
			t.Fatal(err)
		}
		goldenFile(t, golden, got, i == 0 && *update)
		goldenFile(t, "testdata/"+d.UID+".alerts.yaml", rules, i == 0 && *update)
		goldenFile(t, "testdata/"+d.UID+".alerts.promtool.yaml", cases, i == 0 && *update)
	}
}

func goldenFile(t *testing.T, golden string, got []byte, write bool) {
	t.Helper()
	if write {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), string(got)); diff != "" {
		t.Fatalf("%s (-want +got):\n%s", golden, diff)
	}
}

func TestGridHeight(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		height    uint32
		newRow    bool
		wantError string
	}{
		{"wrapped line", math.MaxUint32, false, "rows[0].panels[0].height"},
		{"row header", math.MaxUint32 - 1, true, "rows[1]"},
		{"next row panel", math.MaxUint32 - 2, true, "rows[1].panels[0].height"},
		{"exact fit", math.MaxUint32 - 3, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			first := spec.Panel{Type: "stat", Width: 24, Height: tc.height}
			second := spec.Panel{Type: "stat", Width: 1, Height: 1}
			rows := []spec.Row{{Panels: []spec.Panel{first, second}}}
			if tc.newRow {
				rows[0].Panels = rows[0].Panels[:1]
				rows = append(rows, spec.Row{Panels: []spec.Panel{second}})
			}
			_, err := render.Render(spec.Dashboard{Rows: rows})
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError+": grid height exceeds") {
				t.Fatalf("expected grid height error at %s, got %v", tc.wantError, err)
			}
		})
	}
}
