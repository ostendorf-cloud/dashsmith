// SPDX-License-Identifier: Apache-2.0

package render

import (
	"maps"

	"go.yaml.in/yaml/v3"

	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

type ruleGroup struct {
	Name  string
	Rules []rule
}
type rule struct {
	Alert, Expr         string
	For                 string `yaml:"for,omitempty"`
	KeepFiringFor       string `yaml:"keep_firing_for,omitempty"`
	Labels, Annotations map[string]string
}
type suite struct {
	RuleFiles []string `yaml:"rule_files"`
	Tests     []evaluation
}
type evaluation struct {
	Name, Interval string
	Input          []spec.Series `yaml:"input_series"`
	Checks         []assertion   `yaml:"alert_rule_test"`
}
type assertion struct {
	EvalTime  string `yaml:"eval_time"`
	AlertName string
	Expected  []spec.Expectation `yaml:"exp_alerts"`
}

// Alerts returns the rule file and its sibling promtool suite, or nil for both.
func Alerts(d spec.Dashboard) ([]byte, []byte, error) {
	if len(d.Alerts) == 0 {
		return nil, nil, nil
	}
	group := ruleGroup{Name: d.UID}
	tests := suite{RuleFiles: []string{d.UID + ".alerts.yaml"}}
	for _, a := range d.Alerts {
		group.Rules = append(group.Rules, rule{a.Name, a.Expr, a.For, a.KeepFiringFor, a.Labels, a.Annotations})
		tests.Tests = append(tests.Tests, evaluate(a, "fires", a.Fires), evaluate(a, "silent", a.Silent))
	}
	rules, err := yaml.Marshal(struct{ Groups []ruleGroup }{[]ruleGroup{group}})
	if err != nil {
		return nil, nil, err
	}
	cases, err := yaml.Marshal(tests)
	return rules, cases, err
}

func evaluate(a spec.Alert, name string, c spec.AlertCase) evaluation {
	check := assertion{EvalTime: c.EvalTime, AlertName: a.Name}
	for _, instance := range c.Expected {
		labels, annotations := maps.Clone(a.Labels), maps.Clone(a.Annotations)
		maps.Copy(labels, instance.Labels)
		maps.Copy(annotations, instance.Annotations)
		check.Expected = append(check.Expected, spec.Expectation{Labels: labels, Annotations: annotations})
	}
	return evaluation{a.Name + " " + name, c.Interval, c.Input, []assertion{check}}
}
