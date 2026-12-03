// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import (
	"github.com/sapcc/go-api-declarations/internal/units"
	"github.com/sapcc/go-api-declarations/liquid"
)

// AvailabilityZone is the name of an availability zone.
// Some special values are enumerated below.
type AvailabilityZone = liquid.AvailabilityZone

const (
	// AvailabilityZoneAny marks values that are not bound to a specific AZ
	// (see documentation on [Topology] values for when this is used).
	AvailabilityZoneAny AvailabilityZone = liquid.AvailabilityZoneAny
	// AvailabilityZoneUnknown marks values that are bound to an unknown AZ
	// (e.g. usage by assets in error states that cannot be associated with any known AZ).
	AvailabilityZoneUnknown AvailabilityZone = liquid.AvailabilityZoneUnknown
)

// Topology is an enum describing how capacity and usage reported by a certain resource or rate is structured.
// Possible values are enumerated below.
type Topology = liquid.Topology

const (
	// FlatTopology is a topology for resources that are not AZ-aware at all.
	// In reports for this resource, AvailabilityZones will contain exactly one key, [AvailabilityZoneAny].
	FlatTopology = liquid.FlatTopology
	// AZAwareTopology is a topology for resources that can measure capacity and usage by AZ.
	// In reports for this resource, AvailabilityZones will contain one key for each AZ.
	// There may also be an entry for [AvailabilityZoneUnknown] if needed.
	// There may also be an entry for [AvailabilityZoneAny] if part of or all quota is not bound to a specific AZ.
	AZAwareTopology = liquid.AZAwareTopology
	// AZSeparatedTopology is like AZAwareTopology, but quota is also strictly AZ-aware.
	// Reports for this resource will look like those for AZAwareTopology, except there will never be an entry for [AvailabilityZoneAny].
	AZSeparatedTopology = liquid.AZSeparatedTopology
)

// Unit represents the unit a resource or rate is measured in.
type Unit = units.Unit

var (
	// UnitPiece is used for countable (rather than measurable) resources or rates.
	UnitPiece = units.UnitPiece

	// UnitBytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitBytes = units.UnitBytes
	// UnitKibibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitKibibytes = units.UnitKibibytes
	// UnitMebibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitMebibytes = units.UnitMebibytes
	// UnitGibibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitGibibytes = units.UnitGibibytes
	// UnitTebibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitTebibytes = units.UnitTebibytes
	// UnitPebibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitPebibytes = units.UnitPebibytes
	// UnitExbibytes is exactly that. Its MultiplyBy() method can be used to instantiate non-standard units.
	UnitExbibytes = units.UnitExbibytes
)
