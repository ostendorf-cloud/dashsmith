// SPDX-License-Identifier: Apache-2.0

package spec

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/prometheus/common/model"
	"go.yaml.in/yaml/v3"
)

// Alert includes the effective labels and annotations for one rule.
type Alert struct {
	Name, Expr, For, KeepFiringFor string
	Labels, Annotations            map[string]string
	Fires, Silent                  AlertCase
}

// AlertCase describes one independent promtool evaluation.
type AlertCase struct {
	Input              []Series
	EvalTime, Interval string
	Expected           []Expectation
}

// Series supplies samples in promtool notation.
type Series struct{ Series, Values string }

// Expectation supplies instance labels and expanded templates.
type Expectation struct {
	Labels      map[string]string `yaml:"exp_labels"`
	Annotations map[string]string `yaml:"exp_annotations"`
}

var alertName = regexp.MustCompile("^[A-Z][A-Za-z0-9]*$")

func (f field) alerts(uid string) []Alert {
	var alerts []Alert
	seen := map[string]bool{}
	for _, item := range f.items(0, 0) {
		m := item.object("name", "expr", "severity", "summary", "description", "for", "keep_firing_for", "labels", "tests")
		name := m["name"].required()
		anchor := strings.ToLower(name)
		if !alertName.MatchString(name) {
			m["name"].problem("expected CamelCase")
		} else if seen[anchor] {
			m["name"].problem("duplicate runbook anchor")
		}
		seen[anchor] = true
		severity := m["severity"].required()
		if severity != "critical" && severity != "warning" {
			m["severity"].problem("expected critical or warning")
		}
		labels := m["labels"].labelMap()
		if _, ok := labels[model.MetricNameLabel]; ok {
			m["labels"].problem("__name__ is reserved")
		}
		if _, ok := labels["severity"]; ok {
			m["labels"].problem("severity is set by the rule")
		}
		labels["severity"] = severity
		if owner, ok := labels["owner"]; !ok {
			labels["owner"] = uid
		} else if strings.TrimSpace(owner) == "" {
			m["labels"].problem("owner must not be blank")
		}
		a := Alert{
			Name: name, Expr: m["expr"].required(), For: m["for"].duration("", false), KeepFiringFor: m["keep_firing_for"].duration("", false), Labels: labels,
			Annotations: map[string]string{"summary": m["summary"].required(), "description": m["description"].required(), "runbook_url": "RUNBOOK_URL#" + anchor},
		}
		tests := m["tests"].object("fires", "silent")
		a.Fires = tests["fires"].alertCase(a, true)
		a.Silent = tests["silent"].alertCase(a, false)
		alerts = append(alerts, a)
	}
	return alerts
}

func (f field) duration(fallback string, positive bool) string {
	if f.node == nil {
		return fallback
	}
	s := f.value("")
	d, err := model.ParseDuration(s)
	if err != nil || d < 0 {
		f.problem("expected nonnegative Prometheus duration")
	} else if positive && d == 0 {
		f.problem("expected positive interval")
	}
	return s
}

func (f field) labelMap() map[string]string {
	out := map[string]string{}
	if f.node == nil {
		return out
	}
	if f.node.Kind != yaml.MappingNode {
		f.problem("expected mapping")
		return out
	}
	for i := 0; i < len(f.node.Content); i += 2 {
		key := f.node.Content[i]
		k := key.Value
		child := field{f.path + "." + k, false, f.node.Content[i+1], f.problems}
		if key.ShortTag() != "!!str" || !model.LegacyValidation.IsValidLabelName(k) {
			child.problem("invalid label name")
		}
		if _, ok := out[k]; ok {
			child.problem("duplicate key")
		}
		out[k] = child.value("")
	}
	return out
}

func (f field) alertCase(a Alert, fires bool) AlertCase {
	keys := []string{"input_series", "eval_time", "interval"}
	if fires {
		keys = append(keys, "exp_alerts")
	}
	m := f.object(keys...)
	c := AlertCase{Interval: m["interval"].duration("1m", true), EvalTime: m["eval_time"].duration("", false)}
	if m["eval_time"].node == nil {
		m["eval_time"].problem("required")
	}
	if m["input_series"].node == nil {
		m["input_series"].problem("required")
	}
	for _, s := range m["input_series"].items(0, 0) {
		pair := s.object("series", "values")
		c.Input = append(c.Input, Series{pair["series"].required(), pair["values"].required()})
	}
	if fires {
		for _, e := range m["exp_alerts"].items(1, 0) {
			x := e.object("exp_labels", "exp_annotations")
			c.Expected = append(c.Expected, Expectation{x["exp_labels"].expected(a.Labels, true), x["exp_annotations"].expected(a.Annotations, false)})
		}
	}
	return c
}

func (f field) expected(rule map[string]string, allowExtra bool) map[string]string {
	values := f.labelMap()
	for _, k := range slices.Sorted(maps.Keys(rule)) {
		_, present := values[k]
		if strings.Contains(rule[k], "{{") {
			if !present {
				f.problem("missing rendered " + k)
			}
		} else if present {
			f.problem("cannot override fixed " + k)
		}
	}
	if !allowExtra {
		for _, k := range slices.Sorted(maps.Keys(values)) {
			if _, ok := rule[k]; !ok {
				f.problem("unexpected annotation " + k)
			}
		}
	}
	return values
}
