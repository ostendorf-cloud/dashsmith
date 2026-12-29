// SPDX-License-Identifier: Apache-2.0

package draft

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

// These names are tokens that PromQL cannot parse as bare metric identifiers.
func reserved(name string) bool {
	switch strings.ToLower(name) {
	case "on", "ignoring", "group_left", "group_right", "bool", "atan2", "inf", "nan":
		return true
	}
	return false
}

func series(name string) string {
	const filters = `job=~"$job", instance=~"$instance"}`
	if reserved(name) {
		return fmt.Sprintf(`{__name__="%s", `, name) + filters
	}
	return name + "{" + filters
}

func usableBounds(bounds map[string]bool) bool {
	var finite, terminal bool
	for bound := range bounds {
		v, err := strconv.ParseFloat(bound, 64)
		if err != nil || math.IsNaN(v) {
			return false
		}
		if math.IsInf(v, 1) {
			terminal = true
		} else if !math.IsInf(v, -1) {
			finite = true
		}
	}
	return finite && terminal
}

func pairedSummary(f metrics.Family) bool {
	for _, group := range f.Groups {
		if !group.Sum || !group.Count {
			return false
		}
	}
	return len(f.Groups) > 0
}

func panel(f metrics.Family) (spec.Panel, string) {
	name := f.Name
	total := strings.HasSuffix(name, "_total")
	expr, op := series(name), "value"
	switch {
	case f.Type == "gauge" && total:
		return spec.Panel{}, "gauge ends in _total"
	case f.Type == "info" || name == "target_info" || strings.HasSuffix(name, "_build_info"):
		return spec.Panel{}, ""
	case f.Type == "histogram":
		if !f.Samples[name+"_bucket"] || len(f.Values["le"]) == 0 {
			return spec.Panel{}, "missing histogram buckets"
		}
		for _, group := range f.Groups {
			if !usableBounds(group.Bounds) {
				return spec.Panel{}, "expected a finite histogram bound and +Inf"
			}
		}
		op = "p95"
		expr = "histogram_quantile(0.95, " + rate(f, "_bucket") + ")"
	case f.Type == "summary":
		switch {
		case f.Samples[name] && len(f.Values["quantile"]) > 0:
			op = "quantiles"
		case pairedSummary(f):
			op = "mean"
			expr = rate(f, "_sum") + " / " + rate(f, "_count")
		default:
			return spec.Panel{}, "missing quantiles or summary sum and count"
		}
	case !f.Samples[name]:
		return spec.Panel{}, "missing primary series"
	case f.Type == "counter" || total:
		op = "rate"
		expr = rate(f, "")
		name = strings.TrimSuffix(name, "_total")
	case f.Type == "gauge" && strings.HasSuffix(name, "_timestamp_seconds"):
		op = "age"
		expr = "time() - " + expr
	}
	desc := strings.TrimSpace(f.Help)
	if desc == "" {
		typ := f.Type
		if typ == "unknown" {
			typ = "untyped"
		}
		desc = fmt.Sprintf("%s (%s).", f.Name, typ)
	}
	return spec.Panel{Type: "timeseries", Title: human(name, "_") + " (" + op + ")", Description: desc, Unit: unit(name, op == "rate"), Queries: []spec.Query{{Expr: expr}}}, ""
}

func rate(f metrics.Family, suffix string) string {
	var extra []string
	for k, values := range f.Values {
		if k == "__name__" || k == "instance" || k == "quantile" || k == "le" || strings.HasPrefix(k, "otel_scope_") || len(values) > 10 {
			continue
		}
		extra = append(extra, k)
	}
	slices.Sort(extra)
	for i, label := range extra {
		if strings.EqualFold(label, "Inf") || strings.EqualFold(label, "NaN") || strings.EqualFold(label, "without") {
			extra[i] = strconv.Quote(label)
		}
	}
	group := append([]string{"instance"}, extra...)
	if suffix == "_bucket" {
		group = append(group, "le")
	}
	return fmt.Sprintf("sum by (%s) (rate(%s[$__rate_interval]))", strings.Join(group, ", "), series(f.Name+suffix))
}

func unit(name string, rate bool) string {
	switch {
	case strings.HasSuffix(name, "_seconds"):
		return "s"
	case strings.HasSuffix(name, "_bytes"):
		if rate {
			return "Bps"
		}
		return "bytes"
	case strings.HasSuffix(name, "_ratio"):
		return "percentunit"
	case rate:
		return "ops"
	default:
		return "none"
	}
}
