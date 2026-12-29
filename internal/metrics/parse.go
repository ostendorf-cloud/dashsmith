// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"bytes"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/prometheus/common/model"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/model/textparse"
)

// Family holds metadata and the distinct names and label values observed across its series.
type Family struct {
	Name, Type, Help, Unit string
	Samples                map[string]bool
	Values                 map[string]map[string]bool
	Groups                 map[string]*Components
}

// Components records related series for one label set, excluding the metric name and bucket bound.
type Components struct {
	Bounds     map[string]bool
	Sum, Count bool
}

func parse(b []byte, media string) ([]Family, error) {
	last := bytes.TrimSpace(b)
	open := media == "application/openmetrics-text" || (media != "text/plain" && string(last[bytes.LastIndexByte(last, '\n')+1:]) == "# EOF")
	var p textparse.Parser
	if open {
		p = textparse.NewOpenMetricsParser(b, nil)
	} else {
		p = textparse.NewPromParser(b, nil, false)
	}
	type declaration struct {
		name string
		kind textparse.Entry
	}
	seen := map[declaration]bool{}
	metadata := map[string]*Family{}
	samples := map[string][]labels.Labels{}
	for {
		entry, err := p.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New("malformed metrics snapshot")
		}
		var declared *Family
		switch entry {
		case textparse.EntryHelp:
			name, h := p.Help()
			declared = family(metadata, string(name))
			declared.Help = string(h)
		case textparse.EntryType:
			name, typ := p.Type()
			declared = family(metadata, string(name))
			declared.Type = string(typ)
		case textparse.EntryUnit:
			name, u := p.Unit()
			declared = family(metadata, string(name))
			declared.Unit = string(u)
		case textparse.EntrySeries:
			var ls labels.Labels
			p.Labels(&ls)
			name := ls.Get(model.MetricNameLabel)
			if _, dup := ls.HasDuplicateLabelNames(); name == "" || dup || !ls.IsValid(model.LegacyValidation) {
				return nil, errors.New("invalid series name or labels")
			}
			samples[name] = append(samples[name], ls)
		case textparse.EntryComment:
		case textparse.EntryInvalid, textparse.EntryHistogram:
			return nil, errors.New("unsupported metrics entry")
		}
		if declared != nil {
			key := declaration{declared.Name, entry}
			if seen[key] {
				return nil, errors.New("duplicate metric metadata declaration")
			}
			seen[key] = true
		}
	}
	return associate(metadata, samples, open), nil
}

func family(set map[string]*Family, name string) *Family {
	if set[name] == nil {
		set[name] = &Family{Name: name, Type: "unknown", Samples: map[string]bool{}, Values: map[string]map[string]bool{}}
	}
	return set[name]
}

// Resolve components after parsing so declarations need not precede samples.
func associate(meta map[string]*Family, samples map[string][]labels.Labels, open bool) []Family {
	owners := map[string]*Family{}
	created := map[string]*Family{}
	for _, name := range slices.Sorted(maps.Keys(meta)) {
		f := meta[name]
		switch f.Type {
		case "counter":
			base := strings.TrimSuffix(name, "_total")
			if open {
				f.Name = base + "_total"
			}
			created[base+"_created"] = f
		case "summary", "histogram":
			created[name+"_created"] = f
			for _, suffix := range []string{"_sum", "_count"} {
				owners[name+suffix] = f
			}
			if f.Type == "histogram" {
				owners[name+"_bucket"] = f
			}
		case "info":
			owners[name+"_info"] = f
		}
		owners[f.Name] = f
	}
	result := map[string]*Family{}
	for name, series := range samples {
		f := owners[name]
		if exact := meta[name]; exact != nil && exact.Name == name {
			f = exact
		}
		// Some exporters declare the creation timestamp as a separate gauge.
		if parent := created[name]; parent != nil && (f == nil || f.Type == "gauge" || f.Type == "unknown") {
			f = parent
		}
		if f == nil {
			f = family(result, name)
		}
		f.Samples[name] = true
		for _, ls := range series {
			ls.Range(func(l labels.Label) {
				if f.Values[l.Name] == nil {
					f.Values[l.Name] = map[string]bool{}
				}
				f.Values[l.Name][l.Value] = true
			})
			f.recordComponent(name, ls)
		}
		result[f.Name] = f
	}
	var out []Family
	for _, name := range slices.Sorted(maps.Keys(result)) {
		out = append(out, *result[name])
	}
	return out
}

func (f *Family) recordComponent(name string, ls labels.Labels) {
	switch {
	case f.Type == "histogram" && name == f.Name+"_bucket":
		g := f.group(ls, model.MetricNameLabel, "le")
		if g.Bounds == nil {
			g.Bounds = map[string]bool{}
		}
		g.Bounds[ls.Get("le")] = true
	case f.Type == "summary" && name == f.Name+"_sum":
		f.group(ls, model.MetricNameLabel).Sum = true
	case f.Type == "summary" && name == f.Name+"_count":
		f.group(ls, model.MetricNameLabel).Count = true
	}
}

func (f *Family) group(ls labels.Labels, exclude ...string) *Components {
	key := string(ls.BytesWithoutLabels(nil, exclude...))
	if f.Groups == nil {
		f.Groups = map[string]*Components{}
	}
	if f.Groups[key] == nil {
		f.Groups[key] = &Components{}
	}
	return f.Groups[key]
}
