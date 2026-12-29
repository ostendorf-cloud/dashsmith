// SPDX-License-Identifier: Apache-2.0

// Package draft proposes editable dashboard specs from observed metric families.
package draft

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

// MaxDraftKiB bounds the document passed to the strict YAML loader.
const MaxDraftKiB = 768

var errSize = fmt.Errorf("draft exceeds %d KiB. Please reduce the metrics or labels in the capture or shorten the title", MaxDraftKiB)

type draftBuffer struct {
	data     bytes.Buffer
	exceeded bool
}

func (b *draftBuffer) Write(p []byte) (int, error) {
	if b.data.Len()+len(p) > MaxDraftKiB<<10 {
		b.exceeded = true
		return 0, errSize
	}
	return b.data.Write(p)
}

// YAML returns a validated spec and the reasons for any unexpected omissions.
func YAML(uid, title string, families []metrics.Family) ([]byte, []string, error) {
	if title == "" {
		title = human(uid, "-")
	}
	d := spec.Dashboard{UID: uid, Title: title, Description: "Metrics for " + title + ".", SelectorMetric: selector(families)}
	// Reject oversized fields early. The encoder accounts for escaping and indentation.
	minBytes := len(d.Title) + len(d.Description) + len(d.SelectorMetric)
	rows := map[string][]spec.Panel{}
	runtime := spec.Row{Title: "Runtime"}
	var warnings []string
	ordered := slices.Clone(families)
	slices.SortFunc(ordered, func(a, b metrics.Family) int { return cmp.Compare(a.Name, b.Name) })
	for _, f := range ordered {
		if isRuntime(f.Name) {
			switch f.Name {
			case "process_resident_memory_bytes", "process_cpu_seconds_total", "go_goroutines", "process_open_fds":
			default:
				continue
			}
		}
		p, reason := panel(f)
		if reason != "" {
			warnings = append(warnings, fmt.Sprintf("skip %s: %s", f.Name, reason))
		}
		if p.Type == "" {
			continue
		}
		// Panel keys and indentation alone take over 100 bytes in the draft format.
		const panelOverhead = 100
		minBytes += panelOverhead + len(p.Title) + len(p.Description) + len(p.Queries[0].Expr)
		if minBytes > MaxDraftKiB<<10 {
			return nil, nil, errSize
		}
		if isRuntime(f.Name) {
			runtime.Panels = append(runtime.Panels, p)
			continue
		}
		prefix, _, _ := strings.Cut(f.Name, "_")
		if prefix == "" {
			prefix = "_"
		}
		rows[prefix] = append(rows[prefix], p)
	}
	for _, prefix := range slices.Sorted(maps.Keys(rows)) {
		d.Rows = append(d.Rows, spec.Row{Title: human(prefix, "_"), Panels: rows[prefix]})
	}
	if len(runtime.Panels) > 0 {
		d.Rows = append(d.Rows, runtime)
	}
	if len(d.Rows) == 0 {
		return nil, warnings, errors.New("no usable panels in snapshot")
	}
	var buf draftBuffer
	enc := yaml.NewEncoder(&buf)
	err := enc.Encode(d)
	if err == nil {
		err = enc.Close()
	}
	if buf.exceeded {
		return nil, nil, errSize
	}
	if err != nil {
		return nil, warnings, fmt.Errorf("encode draft: %w", err)
	}
	b := buf.data.Bytes()
	if _, err := spec.Load("draft", b); err != nil {
		return nil, warnings, err
	}
	return b, warnings, nil
}

func human(s, sep string) string {
	text := strings.TrimSpace(strings.ReplaceAll(s, sep, " "))
	if text == "" {
		return s
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

func isRuntime(name string) bool {
	return strings.HasPrefix(name, "go_") || strings.HasPrefix(name, "process_")
}

func selector(fs []metrics.Family) string {
	var build, first string
	for _, f := range fs {
		for name := range f.Samples {
			if reserved(name) || isRuntime(name) || name == "target_info" || strings.HasSuffix(name, "_created") {
				continue
			}
			if strings.HasSuffix(name, "_build_info") && (build == "" || name < build) {
				build = name
			}
			if first == "" || name < first {
				first = name
			}
		}
	}
	return cmp.Or(build, first, "up")
}
