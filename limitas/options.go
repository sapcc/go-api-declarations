// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import (
	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/liquid"
)

// ServiceType identifies a backend service that can have resources or rates.
//
// This type is used to distinguish service types from other types of string values in structs and function signatures.
//
// TODO: not congruent with the "service type" field from the Keystone catalog anymore -> rename to ServiceName for consistency?
// TODO: if renaming, then also fix all instances of "service type" within prose (except where actually refering to the Keystone service catalog)
type ServiceType string

// GenericReportOptions contains query parameter options shared between resources and rates reports.
// It appears in the ReportOptions types of the subpackages.
type GenericReportOptions struct {
	// Area is a grouping, used to filter for multiple services
	Area Option[string] `q:"area"`
	// ServiceType filters services by type
	ServiceType Option[ServiceType] `q:"service"`
	// Category is a grouping, used to filter for multiple resources or rates
	Category Option[liquid.CategoryName] `q:"category"`
	// enrich response with InfoReport
	WithInfo bool `q:"with,value:info"`
}
