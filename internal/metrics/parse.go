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
	metadata := map[string]*Family{}
	samples := map[string]*Family{}
	for {
		entry, err := p.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New("malformed metrics snapshot")
		}
		switch entry {
		case textparse.EntryHelp:
			name, h := p.Help()
			family(metadata, string(name)).Help = string(h)
		case textparse.EntryType:
			name, typ := p.Type()
			family(metadata, string(name)).Type = string(typ)
		case textparse.EntryUnit:
			name, u := p.Unit()
			family(metadata, string(name)).Unit = string(u)
		case textparse.EntrySeries:
			var ls labels.Labels
			p.Labels(&ls)
			name := ls.Get(model.MetricNameLabel)
			if _, dup := ls.HasDuplicateLabelNames(); name == "" || dup || !ls.IsValid(model.LegacyValidation) {
				return nil, errors.New("invalid series name or labels")
			}
			f := family(samples, name)
			ls.Range(func(l labels.Label) {
				if f.Values[l.Name] == nil {
					f.Values[l.Name] = map[string]bool{}
				}
				f.Values[l.Name][l.Value] = true
			})
		case textparse.EntryComment:
		case textparse.EntryInvalid, textparse.EntryHistogram:
			return nil, errors.New("unsupported metrics entry")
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
func associate(meta, samples map[string]*Family, open bool) []Family {
	owners := map[string]*Family{}
	for _, name := range slices.Sorted(maps.Keys(meta)) {
		f := meta[name]
		switch f.Type {
		case "counter":
			base := strings.TrimSuffix(name, "_total")
			if open {
				f.Name = base + "_total"
			}
			owners[base+"_created"] = f
		case "summary", "histogram":
			for _, suffix := range []string{"_sum", "_count", "_created"} {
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
	for name, s := range samples {
		f := owners[name]
		if exact := meta[name]; exact != nil && exact.Name == name {
			f = exact
		}
		if f == nil {
			f = s
		}
		f.Samples[name] = true
		if f != s {
			for label, values := range s.Values {
				if f.Values[label] == nil {
					f.Values[label] = values
				} else {
					maps.Copy(f.Values[label], values)
				}
			}
		}
		result[f.Name] = f
	}
	var out []Family
	for _, name := range slices.Sorted(maps.Keys(result)) {
		out = append(out, *result[name])
	}
	return out
}
