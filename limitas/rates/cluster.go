// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package ratesv2

import (
	"math/big"

	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
)

// ClusterGetResponse is the response type for GET /v2/rates/cluster.
// It contains the latest state of all dynamic rate data for the whole cluster.
// This can only contain summed data from project level.
type ClusterGetResponse struct {
	// InfoReport is what GET /v2/rates/info would report.
	// It is only returned when the respective query option with=info is set.
	InfoReport    Option[InfoReport] `json:"info,omitzero"`
	ClusterReport ClusterReport      `json:"clusterReport"`
}

// ClusterReport groups services of the whole cluster into areas,
// which are defined in the config.
// It appears in [ClusterGetResponse].
type ClusterReport struct {
	Areas map[limitas.AreaName]ClusterAreaReport `json:"areas"`
}

// ClusterAreaReport contains data for one area.
// It appears in [ClusterReport].
type ClusterAreaReport struct {
	Services map[limitas.ServiceName]ClusterServiceReport `json:"services"`
}

// ClusterServiceReport contains data for one service.
// It appears in [ClusterAreaReport].
type ClusterServiceReport struct {
	Categories map[limitas.CategoryName]ClusterCategoryReport `json:"categories"`
}

// ClusterCategoryReport groups rates into categories, which are defined in the config.
// It appears in [ClusterServiceReport].
type ClusterCategoryReport struct {
	Rates map[limitas.RateName]ClusterRateReport `json:"rates"`
}

// ClusterRateReport contains data for one rate.
// It appears in [ClusterCategoryReport].
//
// The set of keys in the AvailabilityZones field depends on the rate's topology, as described in the documentation for type [Topology].
type ClusterRateReport struct {
	AvailabilityZones map[limitas.AvailabilityZone]ClusterAvailabilityZoneReport `json:"availabilityZones"`
}

// ClusterAvailabilityZoneReport contains data for one availability zone.
// It appears in [ClusterRateReport].
type ClusterAvailabilityZoneReport struct {
	// If the rate does not report usage, this field will contain None.
	Usage Option[*big.Int] `json:"usage,omitzero"`
}
