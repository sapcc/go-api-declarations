// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package ratesv2

import (
	. "go.xyrillian.de/gg/option"

	limesrates "github.com/sapcc/go-api-declarations/limes/rates"
	"github.com/sapcc/go-api-declarations/limitas"
)

// InfoReport is the response type for GET /v2/rates/info.
// It contains all metadata information about the cluster's services and rates.
type InfoReport struct {
	// All AZs known to Limes (excluding pseudo-AZs like "any").
	AllAZs []limitas.AvailabilityZone `json:"all_azs"`
	// The Area is a grouping of multiple services which serve similar purposes.
	// E.g. compute, storage, network, etc.
	Areas map[limitas.Area]AreaInfoReport `json:"service_areas"`
}

// AreaInfoReport groups services into areas, which are defined in the config.
// It appears in [InfoReport].
type AreaInfoReport struct {
	DisplayName string                                    `json:"display_name"`
	Services    map[limitas.ServiceType]ServiceInfoReport `json:"services"`
}

// ServiceInfoReport contains details about a service.
// It appears in [AreaInfoReport].
type ServiceInfoReport struct {
	Version     int64                                       `json:"version"`
	DisplayName string                                      `json:"display_name"`
	Categories  map[limitas.CategoryName]CategoryInfoReport `json:"categories"`
}

// CategoryInfoReport groups rates into categories.
// It appears in [ServiceInfoReport].
//
// Currently, there is no way to configure rates into categories, so all rates
// reside within a category with the same name as the service.
// This structure currently only exists for symmetry with [resourcesv2.InfoReport],
// and for being able to add full support for categories later if required.
type CategoryInfoReport struct {
	DisplayName string                              `json:"display_name"`
	Rates       map[limitas.RateName]RateInfoReport `json:"rates"`
}

// RateInfoReport contains details about a rate.
// It appears in [CategoryInfoReport].
type RateInfoReport struct {
	DisplayName          string                    `json:"display_name"`
	Unit                 limitas.Unit              `json:"unit,omitzero"`
	Topology             limitas.Topology          `json:"topology"`
	HasUsage             bool                      `json:"has_usage"`
	ProjectDefaultLimit  uint64                    `json:"project_default_limit,omitempty"`
	ProjectDefaultWindow Option[limesrates.Window] `json:"project_default_window,omitzero"`
}
