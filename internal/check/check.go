// SPDX-License-Identifier: Apache-2.0

// Package check compares rendered dashboards and PromQL references with local JSON and a snapshot.
package check

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/prometheus/prometheus/promql/parser"

	"github.com/ostendorf-cloud/dashsmith/internal/metrics"
	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

// Input keeps the spec location alongside the bytes build would write.
type Input struct {
	Path string
	Spec spec.Dashboard
	JSON []byte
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
		if err := compare(dir, in); err != nil {
			findings = append(findings, err)
		}
		d := in.Spec
		ignored = append(ignored, d.IgnoredMetrics...)
		if !c.fixed(d.SelectorMetric, d.ExternalMetrics) {
			findings = append(findings, fmt.Errorf("%s: selector_metric: gone: %s", in.Path, d.SelectorMetric))
		}
		for i, r := range d.Rows {
			for j, p := range r.Panels {
				for k, q := range p.Queries {
					for _, issue := range c.expression(q.Expr, d.ExternalMetrics) {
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

func compare(dir string, in Input) error {
	file := filepath.Join(dir, in.Spec.UID+".json")
	data, err := os.ReadFile(file) //nolint:gosec // The CLI supplies the directory and spec.Load validates the UID.
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s (%s): %w", in.Path, in.Spec.UID, err)
	}
	if err != nil || !bytes.Equal(data, in.JSON) {
		return fmt.Errorf("%s (%s): stale: %s", in.Path, in.Spec.UID, file)
	}
	return nil
}
