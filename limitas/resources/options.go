// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	"time"

	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
	"github.com/sapcc/go-api-declarations/liquid"
)

// ReportOptions contains query parameter options for resource reports.
// It appears in types [ClusterReportOptions], [DomainReportOptions] and [ProjectReportOptions].
type ReportOptions struct {
	limitas.GenericReportOptions
	// ResourceName filters resources by name
	ResourceName Option[liquid.ResourceName] `q:"resource"`
	// WithCommitmentStats enriches the response with Committed values
	WithCommitmentStats bool `q:"with,value:commitment_stats"`
}

// ClusterReportOptions contains query parameter options for cluster resource reports.
type ClusterReportOptions struct {
	ReportOptions
	// WithTiming enriches the response with ScrapedAt values
	WithTiming bool `q:"with,value:timing"`
	// WithSubcapacities enriches the response with Subcapacities values
	WithSubcapacities bool `q:"with,value:subcapacities"`
}

// DomainReportOptions contains query parameter options for domain resource reports.
type DomainReportOptions struct {
	ReportOptions
}

// ProjectReportOptions contains query parameter options for project resource reports.
type ProjectReportOptions struct {
	ReportOptions
	// WithUserSpecifiedConstraints enriches the response with MaxQuota and ForbidAutogrowth values
	WithUserSpecifiedConstraints bool `q:"with,value:constraints"`
	// WithTiming enriches the response with ScrapedAt values which is only allowed for users with certain permissions
	WithTiming bool `q:"with,value:timing"`
	// WithSubresources enriches the response with Subresources values which is only allowed for users with certain permissions
	WithSubresources bool `q:"with,value:subresources"`
	// WithHistoricalUsage enriches the response with HistoricalUsage values which is only allowed for users with certain permissions
	WithHistoricalUsage bool `q:"with,value:historical_usage"`
	// DomainUUID is a special entity filter which is only allowed for users with certain permissions
	DomainUUID Option[string] `q:"domain_uuid"`
}

// CommitmentListOptions contains query parameters for GET /v2/commitments.
type CommitmentListOptions struct {
	// main filters; at least one of these must be given; the following are not compatible with each other
	ProjectUUID Option[liquid.ProjectUUID] `q:"project_uuid"` // if given, must be below authenticated scope; if not given, shows all commitments within authenticated scope (except if OnlyPublic = true, see there)
	OnlyPublic  bool                       `q:"public"`       // list all commitments in all projects that have transfer_status = "public" (for marketplace usecase)
	DomainUUID  Option[string]             `q:"domain_uuid"`  // if given, must be below authenticated scope; if not given, shows all commitments within authenticated scope (except if OnlyPublic = true, see there)
	// the service/resource related filters are also considered main filters; if category or resource are given, service is mandatory
	ServiceType  Option[limitas.ServiceType] `q:"service"`
	Category     Option[liquid.CategoryName] `q:"category"`
	ResourceName Option[liquid.ResourceName] `q:"resource"`

	// extra filters
	UpdatedAfter Option[time.Time] `q:"updated_after,format:RFC3339"` // any change on the commitment is considered an update
	WithObsolete bool              `q:"with,value:obsolete"`          // returns deleted, superseded and expired commitments; only allowed for users with certain permissions
}
