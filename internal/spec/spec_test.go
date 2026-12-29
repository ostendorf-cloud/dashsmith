// SPDX-License-Identifier: Apache-2.0

package spec_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

const valid = `uid: service-1
title: Service
description: Is it up?
rows:
  - title: Health
    panels:
      - type: stat
        title: Instances
        description: Instances online
        unit: none
        queries: [{expr: up}]`

func TestDefaults(t *testing.T) {
	t.Parallel()
	for _, kind := range spec.PanelTypes() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			d, err := spec.Load("service.yaml", []byte(strings.Replace(valid, "stat", kind, 1)))
			if err != nil {
				t.Fatal(err)
			}
			p := spec.Panel{Type: kind, Title: "Instances", Description: "Instances online", Unit: "none", Width: 12, Height: 8, Queries: []spec.Query{{Expr: "up"}}}
			if kind == "stat" {
				p.Width, p.Height = 4, 4
			}
			want := spec.Dashboard{UID: "service-1", Title: "Service", Description: "Is it up?", Refresh: "1m", TimeFrom: "now-6h", SelectorMetric: "up", Rows: []spec.Row{{Title: "Health", Panels: []spec.Panel{p}}}}
			if diff := cmp.Diff(want, d); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestProblems(t *testing.T) {
	t.Parallel()
	const panel = "rows[0].panels[0]."
	for _, tc := range []struct{ from, to, want string }{
		{"uid: service-1", "", "uid: required"},
		{"service-1", "-abc", "uid: must match"},
		{"service-1", "Bad_ID", "uid: must match"},
		{"service-1", strings.Repeat("x", 41), "uid: must match"},
		{"title: Service", "", "title: required"},
		{"description: Is it up?", "", "description: required"},
		{"rows:", "other:", "rows: at least one"},
		{"title: Health", "title: ''", "rows[0].title: required"},
		{"panels:", "other:", "rows[0].panels: at least one"},
		{"type: stat", "type: gauge", panel + "type: expected stat"},
		{"title: Instances", "", panel + "title: required"},
		{"description: Instances online", "", panel + "description: required"},
		{"unit: none", "", panel + "unit: required"},
		{"unit: none", "unti: none", panel + "unti: unknown key"},
		{"unit: none", "unit: none\n        unit: ms", panel + "unit: duplicate key"},
		{"unit: none", "width: 0", panel + "width: must be between"},
		{"unit: none", "width: 25", panel + "width: must be between"},
		{"unit: none", "width: '4'", panel + "width: expected integer"},
		{"unit: none", "height: 0", panel + "height: must be at least"},
		{"[{expr: up}]", "[]", panel + "queries: at least one"},
		{"[{expr: up}]", "[" + strings.Repeat("{expr: up},", 11) + "]", panel + "queries: at most 10"},
		{"expr: up", "legend: up", panel + "queries[0].expr: required"},
		{"expr: up", "bad: up", panel + "queries[0].bad: unknown key"},
		{"[{expr: up}]", "up", panel + "queries: expected list"},
		{"title: Service", "title: []", "title: expected string"},
		{valid, valid + "\n---\n{}", "expected one document"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			_, err := spec.Load("service.yaml", []byte(strings.Replace(valid, tc.from, tc.to, 1)))
			if err == nil || !strings.Contains(err.Error(), "service.yaml: "+tc.want) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestCollectErrors(t *testing.T) {
	t.Parallel()
	_, err := spec.Load("a.yaml", []byte("{}"))
	if err == nil {
		t.Fatal("accepted empty dashboard")
	}
	for _, key := range []string{"uid", "title", "description", "rows"} {
		if !strings.Contains(err.Error(), "a.yaml: "+key+":") {
			t.Errorf("missing %s in %v", key, err)
		}
	}
}
