// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
)

// DomainGetResponse is the response type for GET /v2/resources/domains(/:domain_uuid)?.
// It contains the latest state of all dynamic resource data for one or many domains.
// This can only contain summed data from project level.
type DomainGetResponse struct {
	// InfoReport is what GET /v2/resources/info would report.
	// It is only returned when the respective query option with=info is set.
	InfoReport    Option[InfoReport]                  `json:"info,omitzero"`
	DomainReports map[limitas.DomainUUID]DomainReport `json:"domains"`
}

// DomainReport groups all services for one domain into areas,
// which are defined in the config.
// It appears in [DomainGetResponse].
type DomainReport struct {
	limitas.DomainMetadata
	Areas map[limitas.AreaName]DomainAreaReport `json:"areas"`
}

// DomainAreaReport contains data for one area.
// It appears in [DomainReport].
type DomainAreaReport struct {
	Services map[limitas.ServiceName]DomainServiceReport `json:"services"`
}

// DomainServiceReport contains data for one service.
// It appears in [DomainAreaReport].
type DomainServiceReport struct {
	Categories map[limitas.CategoryName]DomainCategoryReport `json:"categories"`
}

// DomainCategoryReport groups resources into categories, which are defined in the config.
// It appears in [DomainServiceReport].
type DomainCategoryReport struct {
	Resources map[limitas.ResourceName]DomainResourceReport `json:"resources"`
}

// DomainResourceReport contains data for one resource.
// It appears in [DomainCategoryReport].
//
// The set of keys in the AvailabilityZones field depends on the resource's topology, as described in the documentation for type [Topology].
type DomainResourceReport struct {
	AvailabilityZones map[limitas.AvailabilityZone]DomainAvailabilityZoneReport `json:"availabilityZones"`
}

// DomainAvailabilityZoneReport contains the data for an availability zone.
// It appears in [DomainResourceReport].
type DomainAvailabilityZoneReport struct {
	// Usage is the sum of the usages across projects in this domain as reported by the service.
	Usage uint64 `json:"usage"`
	// Committed is the sum of committed amounts across projects in this domain grouped by their Status and then CommitmentDuration.
	// It is populated sparsely, so that only status and durations which exist will appear.
	// It is only returned when the resource supports commitments.
	// It is only returned when the respective query option with=commitment_stats is set.
	Committed map[CommitmentStatus]map[CommitmentDuration]uint64 `json:"committed,omitempty"`
	// CommittedConfirmedUnutilized is the sum of CommittedConfirmed - Usage for each project in this domain.
	// If computed as sum of CommittedConfirmed - sum of Usage, the result is semantically wrong (commitments cannot cover other projects).
	// It is only returned when the resource supports commitments.
	// It is only returned when the respective query option with=commitment_stats is set.
	CommittedConfirmedUnutilized Option[uint64] `json:"committedConfirmedUnutilized,omitzero"`
	// UsageUncommitted can also be derived as sum of Usage - (Committed.Values().Sum() - CommittedConfirmedUnutilized).
	// so this is only reported for convenience purposes.
	// It is only returned when the resource supports commitments.
	// It is only returned when the respective query option with=commitment_stats is set.
	UsageUncommitted Option[uint64] `json:"usageUncommitted,omitzero"`
	// PhysicalUsage is collected per project and then summed, same as Usage.
	PhysicalUsage Option[uint64] `json:"physicalUsage,omitzero"`
}
