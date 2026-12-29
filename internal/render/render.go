// SPDX-License-Identifier: Apache-2.0

// Package render builds classic Grafana dashboards.
package render

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/grafana/grafana-foundation-sdk/go/cog"
	"github.com/grafana/grafana-foundation-sdk/go/cog/variants"
	"github.com/grafana/grafana-foundation-sdk/go/common"
	"github.com/grafana/grafana-foundation-sdk/go/dashboard"
	"github.com/grafana/grafana-foundation-sdk/go/prometheus"
	"github.com/grafana/grafana-foundation-sdk/go/stat"
	"github.com/grafana/grafana-foundation-sdk/go/table"
	"github.com/grafana/grafana-foundation-sdk/go/timeseries"

	"github.com/ostendorf-cloud/dashsmith/internal/spec"
)

func source() common.DataSourceRef {
	return common.DataSourceRef{Type: new("prometheus"), Uid: new("${datasource}")}
}

func variable(label, selector string) *dashboard.QueryVariableBuilder {
	name := strings.ToLower(label)
	query := fmt.Sprintf("label_values(%s, %s)", selector, name)
	return dashboard.NewQueryVariableBuilder(name).Label(label).Datasource(source()).
		Query(dashboard.StringOrMap{String: &query}).Multi(true).IncludeAll(true).AllValue(".+").
		Refresh(dashboard.VariableRefreshOnTimeRangeChanged)
}

// Render returns indented JSON for a validated dashboard.
func Render(d spec.Dashboard) ([]byte, error) {
	//nolint:staticcheck // Decision 0001 requires the classic schema for provisioning.
	b := dashboard.NewDashboardBuilder(d.Title).Uid(d.UID).Readonly().Description(d.Description).
		Tags(d.Tags).Refresh(d.Refresh).Time(d.TimeFrom, "now").
		WithVariable(dashboard.NewDatasourceVariableBuilder("datasource").Type("prometheus").Label("Data source")).
		WithVariable(variable("Job", d.SelectorMetric)).
		WithVariable(variable("Instance", d.SelectorMetric+`{job=~"$job"}`))
	var id, y uint32
	for i, row := range d.Rows {
		if y == math.MaxUint32 {
			return nil, fmt.Errorf("rows[%d]: grid height exceeds %d", i, uint64(math.MaxUint32))
		}
		id++
		b.WithRow(dashboard.NewRowBuilder(row.Title).Id(id).GridPos(dashboard.GridPos{Y: y, W: 24, H: 1}))
		y++
		var x, tallest uint32
		for j, p := range row.Panels {
			if x+p.Width > 24 {
				y += tallest
				x, tallest = 0, 0
			}
			if p.Height > math.MaxUint32-y {
				return nil, fmt.Errorf("rows[%d].panels[%d].height: grid height exceeds %d", i, j, uint64(math.MaxUint32))
			}
			id++
			pos := dashboard.GridPos{X: x, Y: y, W: p.Width, H: p.Height}
			b.WithPanel(panel(p, id, pos))
			x += p.Width
			tallest = max(tallest, p.Height)
		}
		y += tallest
	}
	model, err := b.Build()
	if err != nil {
		return nil, fmt.Errorf("build %s: %w", d.UID, err)
	}
	model.Id = nil
	data, err := json.MarshalIndent(model, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode %s: %w", d.UID, err)
	}
	return append(data, '\n'), nil
}

func panel(p spec.Panel, id uint32, pos dashboard.GridPos) cog.Builder[dashboard.Panel] {
	targets := make([]cog.Builder[variants.Dataquery], 0, len(p.Queries))
	for i, q := range p.Queries {
		query := prometheus.NewDataqueryBuilder().Expr(q.Expr).RefId(string("ABCDEFGHIJ"[i]))
		if p.Type == "timeseries" {
			query.Range()
		} else {
			query.Instant()
		}
		if q.Legend != "" {
			query.LegendFormat(q.Legend)
		}
		if p.Type == "table" {
			query.Format(prometheus.PromQueryFormatTable)
		}
		targets = append(targets, query)
	}
	switch p.Type {
	case "stat":
		return stat.NewPanelBuilder().Id(id).GridPos(pos).Title(p.Title).Description(p.Description).Unit(p.Unit).Datasource(source()).Targets(targets).
			GraphMode(common.BigValueGraphModeNone).ReduceOptions(common.NewReduceDataOptionsBuilder().Calcs([]string{"lastNotNull"}))
	case "table":
		return table.NewPanelBuilder().Id(id).GridPos(pos).Title(p.Title).Description(p.Description).Unit(p.Unit).Datasource(source()).Targets(targets)
	default:
		return timeseries.NewPanelBuilder().Id(id).GridPos(pos).Title(p.Title).Description(p.Description).Unit(p.Unit).Datasource(source()).Targets(targets).
			Legend(common.NewVizLegendOptionsBuilder().ShowLegend(true).Placement(common.LegendPlacementBottom)).
			Tooltip(common.NewVizTooltipOptionsBuilder().Mode(common.TooltipDisplayModeMulti).Sort(common.SortOrderDescending))
	}
}
