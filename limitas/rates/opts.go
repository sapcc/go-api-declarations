// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package ratesv2

import (
	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
	"github.com/sapcc/go-api-declarations/liquid"
)

// ReportOpts contains query parameter options for rate reports.
// It appears in type [ClusterReportOpts], [DomainReportOpts] and [ProjectReportOpts].
type ReportOpts struct {
	limitas.GenericReportOpts
	// RateName filters rates by name
	RateName Option[liquid.RateName] `q:"rate"`
}

// ClusterReportOpts contains query parameter options for cluster rate reports.
type ClusterReportOpts struct {
	ReportOpts
}

// DomainReportOpts contains query parameter options for domain rate reports.
type DomainReportOpts struct {
	ReportOpts
}

// ProjectReportOpts contains query parameter options for project rate reports.
type ProjectReportOpts struct {
	ReportOpts
	// WithTiming enriches the response with ScrapedAt values which is only allowed for users with certain permissions
	WithTiming bool `q:"with,value:timing"`
	// DomainUUID is a special entity filter which is only allowed for users with certain permissions
	DomainUUID Option[string] `q:"domain_uuid"`
}
