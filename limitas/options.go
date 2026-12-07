// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import . "go.xyrillian.de/gg/option"

// GenericReportOptions contains query parameter options shared between resources and rates reports.
// It appears in the ReportOptions types of the subpackages.
type GenericReportOptions struct {
	// Area is a grouping, used to filter for multiple services
	Area Option[AreaName] `q:"area"`
	// ServiceType filters services by type
	ServiceType Option[ServiceType] `q:"service"`
	// Category is a grouping, used to filter for multiple resources or rates
	Category Option[CategoryName] `q:"category"`
	// enrich response with InfoReport
	WithInfo bool `q:"with,value:info"`
}
