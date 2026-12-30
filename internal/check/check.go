// SPDX-License-Identifier: Apache-2.0

// Package check compares rendered dashboards and PromQL references with local files and a snapshot.
package check

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/prometheus/prometheus/promql/parser"

	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

// Input keeps the spec location alongside the bytes build would write.
type Input struct {
	Path               string
	Spec               spec.Dashboard
	JSON, Rules, Tests []byte
	AlertsDir          string
}

// Output with nil data marks a file that should be absent.
type Output struct {
	Dir, Name string
	Data      []byte
}

// Path preserves .. after a symlink so the filesystem resolves it as in os.OpenRoot.
func (out Output) Path() string {
	return out.Dir + string(os.PathSeparator) + out.Name
}

// Outputs lists the exact paths shared by build and check.
func (in Input) Outputs(dir string) []Output {
	alerts := in.AlertsDir
	if alerts == "" {
		alerts = dir
	}
	uid := in.Spec.UID
	return []Output{{dir, uid + ".json", in.JSON}, {alerts, uid + ".alerts.yaml", in.Rules}, {alerts, uid + ".alerts.promtool.yaml", in.Tests}}
}

// Run checks all dashboards against one capture of the same application.
func Run(ctx context.Context, dir, source string, inputs []Input) error {
	families, err := metrics.Read(ctx, source)
	if err != nil {
		return fmt.Errorf("%s: %w", safeSource(source), err)
	}
	c := coverage{samples: map[string]string{}, shown: map[string]bool{}, parser: parser.NewParser(parser.Options{})}
	for _, f := range families {
		for sample := range f.Samples {
			c.samples[sample] = f.Name
		}
	}
	var ignored []string
	var findings []error
	for _, in := range inputs {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, out := range in.Outputs(dir) {
			if err := compare(out); err != nil {
				findings = append(findings, fmt.Errorf("%s (%s): %w", in.Path, in.Spec.UID, err))
			}
		}
		d := in.Spec
		for i, a := range d.Alerts {
			for _, issue := range c.expression(a.Expr, d.ExternalMetrics) {
				findings = append(findings, fmt.Errorf("%s: alerts[%d].expr (%s): %w", in.Path, i, a.Name, issue))
			}
		}
		ignored = append(ignored, d.IgnoredMetrics...)
		if !c.fixed(d.SelectorMetric, d.ExternalMetrics) {
			findings = append(findings, fmt.Errorf("%s: selector_metric: gone: %s", in.Path, d.SelectorMetric))
		}
		for i, r := range d.Rows {
			for j, p := range r.Panels {
				for k, q := range p.Queries {
					for _, issue := range c.expression(variable.ReplaceAllStringFunc(q.Expr, substitute), d.ExternalMetrics) {
						findings = append(findings, fmt.Errorf("%s: rows[%d].panels[%d].queries[%d].expr: %w", in.Path, i, j, k, issue))
					}
				}
			}
		}
	}
	for _, f := range families {
		if !c.shown[f.Name] && !matches(f.Name, ignored) {
			findings = append(findings, fmt.Errorf("%s: not shown: %s", safeSource(source), f.Name))
		}
	}
	return errors.Join(findings...)
}

func safeSource(source string) string {
	if !strings.Contains(source, "://") {
		return source
	}
	u, err := url.Parse(source)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "metrics URL"
	}
	return u.Scheme + "://" + u.Host
}

func compare(out Output) error {
	file := out.Path()
	data, err := os.ReadFile(file) //nolint:gosec // The CLI supplies the directory and spec.Load validates the UID.
	if errors.Is(err, os.ErrNotExist) {
		if out.Data == nil {
			return nil
		}
		return fmt.Errorf("stale: %s (missing)", file)
	}
	if err != nil {
		return err
	}
	if out.Data == nil {
		return fmt.Errorf("stale: %s (leftover)", file)
	}
	if !bytes.Equal(data, out.Data) {
		return fmt.Errorf("stale: %s", file)
	}
	return nil
}
