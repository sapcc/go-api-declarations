// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import . "go.xyrillian.de/gg/option"

// GenericReportOptions contains query parameter options shared between resources and rates reports.
// It appears in the ReportOptions types of the subpackages.
type GenericReportOptions struct {
	// AreaName is a grouping, used to filter for multiple services
	AreaName Option[AreaName] `q:"area"`
	// ServiceName filters services by name
	ServiceName Option[ServiceName] `q:"service"`
	// CategoryName is a grouping, used to filter for multiple resources or rates
	CategoryName Option[CategoryName] `q:"category"`
	// enrich response with InfoReport
	WithInfo bool `q:"with,value:info"`
}
