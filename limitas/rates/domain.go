// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package ratesv2

import (
	"math/big"

	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
)

// DomainGetResponse is the response type for GET /v2/rates/domains(/:domain_uuid)?.
// It contains the latest state of all dynamic rate data for one or many domains.
// This can only contain summed data from project level.
type DomainGetResponse struct {
	// InfoReport is what GET /v2/rates/info would report.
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

// DomainCategoryReport groups rates into categories, which are defined in the config.
// It appears in [DomainServiceReport].
type DomainCategoryReport struct {
	Rates map[limitas.RateName]DomainRateReport `json:"rates"`
}

// DomainRateReport contains data for one rate.
// It appears in [DomainCategoryReport].
//
// The set of keys in the AvailabilityZones field depends on the rate's topology, as described in the documentation for type [Topology].
type DomainRateReport struct {
	AvailabilityZones map[limitas.AvailabilityZone]DomainAvailabilityZoneReport `json:"availabilityZones"`
}

// DomainAvailabilityZoneReport contains data for one availability zone.
// It appears in [DomainRateReport].
type DomainAvailabilityZoneReport struct {
	// If the rate does not report usage, this field will contain None.
	Usage Option[*big.Int] `json:"usage,omitzero"`
}
