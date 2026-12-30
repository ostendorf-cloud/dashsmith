// SPDX-License-Identifier: Apache-2.0

package spec_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

const rule = `
  - name: ApiDown
    expr: up == 0
    severity: critical
    summary: Down
    description: No response
    labels: {team: api}
    for: 1m
    tests:
      fires: {input_series: [], eval_time: 1m, exp_alerts: [{}]}
      silent: {input_series: [], eval_time: 0s}
`

func TestAlert(t *testing.T) {
	base := valid + "\nalerts:" + rule
	d, err := spec.Load("a", []byte(base))
	if err != nil {
		t.Fatal(err)
	}
	a := d.Alerts[0]
	if a.Labels["owner"] != d.UID || a.Silent.Interval != "1m" {
		t.Fatal(a)
	}
	for _, tc := range []struct{ from, to, want string }{
		{"ApiDown", "api_down", "name:"},
		{"expr: up == 0", "expr: ' '", "expr:"},
		{"summary: Down", "", "summary:"},
		{"description: No response", "", "description:"},
		{"critical", "info", "severity:"},
		{"team: api", "bad-key: api", "invalid label"},
		{"team: api", "__name__: api", "labels: __name__ is reserved"},
		{"team: api", "owner: ' '", "owner"},
		{"team: api", "severity: warning", "severity"},
		{"team: api", "team: 3", "expected string"},
		{"for: 1m", "for: -1s", "for:"},
		{"for: 1m", "keep_firing_for: later", "keep_firing_for:"},
		{"for: 1m", "typo: 2", "unknown key"},
		{"tests:", "cases:", "tests:"},
		{"fires:", "fire:", "tests.fires:"},
		{"silent:", "silence:", "tests.silent:"},
		{"eval_time: 0s", "interval: 0s", "positive interval"},
		{"eval_time: 0s", "eval_time: -1m", "eval_time:"},
		{"input_series: []", "extra: []", "input_series:"},
		{"exp_alerts: [{}]", "exp_alerts: []", "exp_alerts:"},
		{"eval_time: 0s", "eval_time: 0s, exp_alerts: []", "silent.exp_alerts:"},
		{"[{}]", "[{exp_labels: {team: foo}}]", "fixed team"},
		{"[{}]", "[{exp_annotations: {other: foo}}]", "unexpected annotation"},
		{"Down\n    description", "'{{ $value }}'\n    description", "missing rendered summary"},
		{"team: api", "team: '{{ $labels.team }}'", "missing rendered team"},
	} {
		_, err := spec.Load("a", []byte(strings.Replace(base, tc.from, tc.to, 1)))
		if err == nil || !strings.Contains(err.Error(), "a: alerts[0].") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.want, err)
		}
	}
	if _, err := spec.Load("a", []byte(base+strings.Replace(rule, "ApiDown", "APIDown", 1))); err == nil || !strings.Contains(err.Error(), "alerts[1].name") {
		t.Fatal(err)
	}
	if _, err := spec.Load("a", []byte("uid: api\ntitle: API\ndescription: Health\nalerts:"+rule)); err == nil || !strings.Contains(err.Error(), "rows:") {
		t.Fatal(err)
	}
}
