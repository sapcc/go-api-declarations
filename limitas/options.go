// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import . "go.xyrillian.de/gg/option"

// GenericReportOptions contains query parameter options that are shared between resources and rates reports.
// It appears in the ReportOptions types of the subpackages.
type GenericReportOptions struct {
	// If set, report only on this area and all services within it.
	AreaName Option[AreaName] `q:"area"`
	// If set, report only on this service and everything within it.
	ServiceName Option[ServiceName] `q:"service"`
	// If set, report only on this category and all resources/rates within it.
	CategoryName Option[CategoryName] `q:"category"`
	// If set, populate the InfoReport field in the response.
	WithInfo bool `q:"with,value:info"`
}
