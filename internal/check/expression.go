// SPDX-License-Identifier: Apache-2.0

package check

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/promql/parser"
)

type coverage struct {
	parser  parser.Parser
	samples map[string]string
	shown   map[string]bool
}

var variable = regexp.MustCompile(`\$(?:\{__[a-zA-Z0-9_]+\}|__[a-zA-Z0-9_]+)`)

func substitute(token string) string {
	switch strings.Trim(token, "${}") {
	case "__interval", "__rate_interval":
		return "1m"
	case "__range":
		return "1h"
	case "__interval_s", "__rate_interval_s":
		return "60"
	case "__interval_ms", "__rate_interval_ms":
		return "60000"
	case "__range_s":
		return "3600"
	case "__range_ms":
		return "3600000"
	}
	return token
}

func (c coverage) expression(expr string, external []string) []error {
	tree, err := c.parser.ParseExpr(variable.ReplaceAllStringFunc(expr, substitute))
	if err != nil {
		return []error{fmt.Errorf("invalid PromQL: %w", err)}
	}
	var issues []error
	parser.Inspect(tree, func(node parser.Node, _ []parser.Node) error {
		v, ok := node.(*parser.VectorSelector)
		if !ok {
			return nil
		}
		for _, m := range v.LabelMatchers {
			if m.Name == "__name__" && m.Type == labels.MatchEqual && m.Value != "" {
				if !matchesMetricName(m.Value, v.LabelMatchers) {
					issues = append(issues, fmt.Errorf("gone: %s", v.String()))
				} else if !c.fixed(m.Value, external) {
					issues = append(issues, fmt.Errorf("gone: %s", m.Value))
				}
				return nil
			}
		}
		if !c.dynamic(v.LabelMatchers) {
			issues = append(issues, fmt.Errorf("gone: %s", v.String()))
		}
		return nil
	})
	return issues
}

func (c coverage) dynamic(matchers []*labels.Matcher) bool {
	found := false
	for sample, family := range c.samples {
		if !matchesMetricName(sample, matchers) {
			continue
		}
		c.shown[family] = true
		found = true
	}
	return found
}

func matchesMetricName(name string, matchers []*labels.Matcher) bool {
	for _, m := range matchers {
		if m.Name == "__name__" && !m.Matches(name) {
			return false
		}
	}
	return true
}

func (c coverage) fixed(name string, external []string) bool {
	if family, ok := c.samples[name]; ok {
		c.shown[family] = true
		return true
	}
	return name == "up" || strings.HasPrefix(name, "scrape_") || name == "ALERTS" || name == "ALERTS_FOR_STATE" || strings.Contains(name, ":") || matches(name, external)
}

func matches(name string, patterns []string) bool {
	for _, pattern := range patterns {
		if ok, _ := path.Match(pattern, name); ok {
			return true
		}
	}
	return false
}
