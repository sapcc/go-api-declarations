// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	"github.com/sapcc/go-api-declarations/limitas"
)

// AvailabilityReport is the response type for GET /v2/resources/availability.
type AvailabilityReport struct {
	Areas map[limitas.AreaName]AreaAvailabilityReport `json:"areas"`
}

// AreaAvailabilityReport groups services into areas, which are defined in the Limes config.
// It appears in [AvailabilityReport].
type AreaAvailabilityReport struct {
	Services map[limitas.ServiceName]ServiceAvailabilityReport `json:"services"`
}

// ServiceAvailabilityReport contains details about a service.
// It appears in [AreaAvailabilityReport].
type ServiceAvailabilityReport struct {
	Categories map[limitas.CategoryName]CategoryAvailabilityReport `json:"categories"`
}

// CategoryAvailabilityReport groups resources into categories, which are defined in the Limes config.
// It appears in [ServiceAvailabilityReport].
type CategoryAvailabilityReport struct {
	Resources map[limitas.ResourceName]ResourceAvailabilityReport `json:"resources"`
}

// ResourceAvailabilityReport contains details about a resource.
// It appears in [CategoryAvailabilityReport].
type ResourceAvailabilityReport struct {
	AvailabilityZones map[limitas.AvailabilityZone]AZResourceAvailabilityReport `json:"availabilityZones"`
}

// AZResourceAvailabilityReport contains details about a single availability zone.
// It appears in [ResourceAvailabilityReport].
type AZResourceAvailabilityReport struct {
	// How much free capacity is available to be consumed in the whole cluster
	// (that is, not used or covered by a commitment yet).
	AvailableCapacity uint64 `json:"available"`
}
