// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	. "go.xyrillian.de/gg/option"

	"github.com/sapcc/go-api-declarations/limitas"
)

// InfoReport is the response type for GET /v2/resources/info.
// It contains all metadata information about the cluster's services and resources.
type InfoReport struct {
	// All AZs known to Limes (excluding pseudo-AZs like "any").
	AllAZs []limitas.AvailabilityZone `json:"allAZs"` // TODO: rename this to "allAvailabilityZones" for compatibility with "availabilityZones" in resource/rate-level reports? or alternatively, rename those to "azs"? (ugh)
	// The Area is a grouping of multiple services which serve similar purposes.
	// E.g. compute, storage, network, etc.
	Areas map[limitas.AreaName]AreaInfoReport `json:"areas"`
}

// AreaInfoReport groups services into areas, which are defined in the Limes config.
// It appears in [InfoReport].
type AreaInfoReport struct {
	DisplayName string                                    `json:"displayName"`
	Services    map[limitas.ServiceName]ServiceInfoReport `json:"services"`
}

// ServiceInfoReport contains details about a service.
// It appears in [AreaInfoReport].
type ServiceInfoReport struct {
	Version     int64                                       `json:"version"`
	DisplayName string                                      `json:"displayName"`
	Categories  map[limitas.CategoryName]CategoryInfoReport `json:"categories"`
}

// CategoryInfoReport groups resources into categories, which are defined in the Limes config.
// It appears in [ServiceInfoReport].
type CategoryInfoReport struct {
	DisplayName string                                      `json:"displayName"`
	Resources   map[limitas.ResourceName]ResourceInfoReport `json:"resources"`
}

// ResourceInfoReport contains details about a resource.
// It appears in [CategoryInfoReport].
type ResourceInfoReport struct {
	DisplayName                 string                          `json:"displayName"`
	Unit                        limitas.Unit                    `json:"unit,omitzero"`
	Topology                    limitas.Topology                `json:"topology"`
	HasCapacity                 bool                            `json:"hasCapacity"`
	HasQuota                    bool                            `json:"hasQuota"`
	CommitmentConfig            Option[CommitmentConfiguration] `json:"commitmentConfig,omitzero"`
	CommitmentConversionTargets []CommitmentConversionTarget    `json:"commitmentConversionTargets,omitempty"` // may only be filled, when CommitmentConfig.IsSome()
}

// CommitmentConversionTarget is the API representation of a target of a commitment conversion on this specific resource.
// The conversion rate is represented as an integer fraction:
// For example, "FromAmount = 2" of the source resource and "ToAmount = 3" of the target resource corresponds to a 2:3 conversion rate.
// It appears in [ResourceInfoReport].
type CommitmentConversionTarget struct { // TODO: "target" is a weird name, conversions _have_ a target instead of being one; suggestion: reuse the name "conversion rule" from the config
	FromAmount         uint64               `json:"from"`
	ToAmount           uint64               `json:"to"`
	TargetServiceName  limitas.ServiceName  `json:"targetService"`
	TargetResourceName limitas.ResourceName `json:"targetResource"`
	OneWay             bool                 `json:"oneWay,omitempty"` // denotes whether this conversion can be reverted
	AllowRounding      bool                 `json:"allowRounding,omitempty"`
}
