// SPDX-License-Identifier: Apache-2.0

package render_test

import (
	"flag"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/dashsmith/internal/render"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

var update = flag.Bool("update", false, "rewrite the golden dashboard")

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
		got, err := render.Render(d)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 && *update {
			if err := os.WriteFile(golden, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(string(want), string(got)); diff != "" {
			t.Fatalf("dashboard (-want +got):\n%s", diff)
		}
	}
}
