// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package ratesv2

import (
	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
	"github.com/sapcc/go-api-declarations/liquid"
)

// ReportOptions contains query parameter options for rate reports.
// It appears in type [ClusterReportOptions], [DomainReportOptions] and [ProjectReportOptions].
type ReportOptions struct {
	limitas.GenericReportOptions
	// RateName filters rates by name
	RateName Option[liquid.RateName] `q:"rate"`
}

// ClusterReportOptions contains query parameter options for cluster rate reports.
type ClusterReportOptions struct {
	ReportOptions
}

// DomainReportOptions contains query parameter options for domain rate reports.
type DomainReportOptions struct {
	ReportOptions
}

// ProjectReportOptions contains query parameter options for project rate reports.
type ProjectReportOptions struct {
	ReportOptions
	// WithTiming enriches the response with ScrapedAt values which is only allowed for users with certain permissions
	WithTiming bool `q:"with,value:timing"`
	// DomainUUID is a special entity filter which is only allowed for users with certain permissions
	DomainUUID Option[string] `q:"domain_uuid"`
}
