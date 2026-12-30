// SPDX-License-Identifier: Apache-2.0

// Package spec reads and validates dashboard files.
package spec

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Dashboard holds a complete dashboard with defaults applied.
type Dashboard struct {
	UID, Title, Description string
	Tags                    []string `yaml:",omitempty"`
	Refresh                 string   `yaml:",omitempty"`
	TimeFrom                string   `yaml:"time_from,omitempty"`
	SelectorMetric          string   `yaml:"selector_metric,omitempty"`
	IgnoredMetrics          []string `yaml:"ignored_metrics,omitempty"`
	ExternalMetrics         []string `yaml:"external_metrics,omitempty"`
	Rows                    []Row
	Alerts                  []Alert `yaml:",omitempty"`
}

// Row groups panels under a heading.
type Row struct {
	Title  string
	Panels []Panel
}

// Panel describes one visualization and its size in grid units.
type Panel struct {
	Type, Title, Description, Unit string
	Width                          uint32 `yaml:",omitempty"`
	Height                         uint32 `yaml:",omitempty"`
	Queries                        []Query
}

// Query pairs a PromQL expression with an optional legend.
type Query struct {
	Expr   string
	Legend string `yaml:",omitempty"`
}

// PanelTypes lists the supported Grafana visualizations.
func PanelTypes() []string { return []string{"stat", "timeseries", "table"} }

var uidPattern = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,39}$")

// ValidUID checks the dashboard identifier before it is used as a filename.
func ValidUID(uid string) bool { return uidPattern.MatchString(uid) }

// Load checks one YAML document and reports field errors together.
func Load(file string, data []byte) (Dashboard, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return Dashboard{}, fmt.Errorf("%s: dashboard: %w", file, err)
	}
	var problems []error
	root := field{file, true, doc.Content[0], &problems}
	d := root.dashboard()
	if err := dec.Decode(&doc); !errors.Is(err, io.EOF) {
		if err != nil {
			root.problem(err.Error())
		} else {
			root.problem("expected one document")
		}
	}
	return d, errors.Join(problems...)
}

// A field keeps the full path even when its value is missing.
type field struct {
	path     string
	root     bool
	node     *yaml.Node
	problems *[]error
}

func (f field) problem(msg string) {
	*f.problems = append(*f.problems, fmt.Errorf("%s: %s", f.path, msg))
}

func (f field) object(keys ...string) map[string]field {
	fields := map[string]field{}
	prefix := f.path
	if f.root {
		prefix += ": "
	} else {
		prefix += "."
	}
	for _, k := range keys {
		fields[k] = field{prefix + k, false, nil, f.problems}
	}
	if f.node == nil || f.node.Kind != yaml.MappingNode {
		f.problem("expected mapping")
		return fields
	}
	for i := 0; i < len(f.node.Content); i += 2 {
		k := f.node.Content[i].Value
		child, ok := fields[k]
		if !ok {
			field{prefix + k, false, nil, f.problems}.problem("unknown key")
			continue
		}
		if child.node != nil {
			child.problem("duplicate key")
			continue
		}
		child.node = f.node.Content[i+1]
		fields[k] = child
	}
	return fields
}

func (f field) items(minimum, maximum int) []field {
	var items []field
	if f.node != nil {
		if f.node.Kind != yaml.SequenceNode {
			f.problem("expected list")
			return nil
		}
		for i, n := range f.node.Content {
			items = append(items, field{fmt.Sprintf("%s[%d]", f.path, i), false, n, f.problems})
		}
	}
	if len(items) < minimum {
		f.problem("at least one entry required")
	}
	if maximum > 0 && len(items) > maximum {
		f.problem(fmt.Sprintf("at most %d entries allowed", maximum))
	}
	return items
}

func (f field) value(fallback string) string {
	if f.node == nil {
		return fallback
	}
	if f.node.Kind != yaml.ScalarNode || f.node.ShortTag() != "!!str" {
		f.problem("expected string")
		return ""
	}
	return f.node.Value
}

func (f field) required() string {
	s := f.value("")
	if strings.TrimSpace(s) == "" {
		f.problem("required")
	}
	return s
}

func (f field) dimension(fallback, max uint32) uint32 {
	if f.node == nil {
		return fallback
	}
	var n uint32
	switch {
	case f.node.ShortTag() != "!!int" || f.node.Decode(&n) != nil:
		f.problem("expected integer")
	case max > 0 && (n < 1 || n > max):
		f.problem("must be between 1 and 24")
	case n < 1:
		f.problem("must be at least 1")
	}
	return n
}

var metricPattern = regexp.MustCompile(`^[a-zA-Z_:*][a-zA-Z0-9_:*]*$`)

func (f field) patterns() []string {
	var patterns []string
	for _, item := range f.items(0, 0) {
		value := item.value("")
		if item.node.ShortTag() != "!!str" {
			continue
		}
		if !metricPattern.MatchString(value) {
			item.problem("expected metric name or pattern with *")
			continue
		}
		patterns = append(patterns, value)
	}
	return patterns
}

func (f field) dashboard() Dashboard {
	m := f.object("uid", "title", "description", "tags", "refresh", "time_from", "selector_metric", "ignored_metrics", "external_metrics", "rows", "alerts")
	d := Dashboard{
		IgnoredMetrics: m["ignored_metrics"].patterns(), ExternalMetrics: m["external_metrics"].patterns(),
		UID: m["uid"].required(), Title: m["title"].required(), Description: m["description"].required(),
		Refresh: m["refresh"].value("1m"), TimeFrom: m["time_from"].value("now-6h"), SelectorMetric: m["selector_metric"].value("up"),
	}
	if d.UID != "" && !ValidUID(d.UID) {
		m["uid"].problem("must match " + uidPattern.String())
	}
	for _, t := range m["tags"].items(0, 0) {
		d.Tags = append(d.Tags, t.value(""))
	}
	d.Alerts = m["alerts"].alerts(d.UID)
	for _, r := range m["rows"].items(1, 0) {
		rm := r.object("title", "panels")
		row := Row{Title: rm["title"].required()}
		for _, p := range rm["panels"].items(1, 0) {
			row.Panels = append(row.Panels, p.panel())
		}
		d.Rows = append(d.Rows, row)
	}
	return d
}

func (f field) panel() Panel {
	m := f.object("type", "title", "description", "unit", "width", "height", "queries")
	p := Panel{Type: m["type"].required(), Title: m["title"].required(), Description: m["description"].required(), Unit: m["unit"].required()}
	var w, h uint32 = 12, 8
	if p.Type == "stat" {
		w, h = 4, 4
	}
	if !slices.Contains(PanelTypes(), p.Type) {
		m["type"].problem("expected " + strings.Join(PanelTypes(), ", "))
	}
	p.Width = m["width"].dimension(w, 24)
	p.Height = m["height"].dimension(h, 0)
	for _, q := range m["queries"].items(1, 10) {
		qm := q.object("expr", "legend")
		p.Queries = append(p.Queries, Query{Expr: qm["expr"].required(), Legend: qm["legend"].value("")})
	}
	return p
}
