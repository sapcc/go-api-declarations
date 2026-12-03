// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import "github.com/sapcc/go-api-declarations/liquid"

// CommitmentStatus is an enum containing the various lifecycle states of type [Commitment].
// Possible values are enumerated below.
type CommitmentStatus = liquid.CommitmentStatus

const (
	// CommitmentStatusPlanned means that the commitment has a ConfirmBy date in the future.
	// Planned commitments are used to notify the cloud about future resource demand.
	// The cloud has not committed to fulfilling this resource demand in the future.
	CommitmentStatusPlanned = liquid.CommitmentStatusPlanned
	// CommitmentStatusPending means that the commitment has a ConfirmBy date in the past, but the cloud has not confirmed it yet.
	// Commitments may be in this state when there is not enough capacity to cover all current resource demands, or if the commitment is subject to approval by cloud operators.
	CommitmentStatusPending = liquid.CommitmentStatusPending
	// CommitmentStatusConfirmed means that the commitment has been confirmed and is being honored by the cloud.
	// Confirmed commitments represent current resource demand that the cloud is able and willing to guarantee.
	CommitmentStatusConfirmed = liquid.CommitmentStatusConfirmed
	// CommitmentStatusSuperseded means that the commitment is no longer being honored by the cloud because it has been replaced by other commitments.
	// For example, when splitting a commitment into two halves, the new commitments will have the same status as the old commitment, and the old commitment will move into this status.
	// Commitments in this status are obsolete, that is: They will not appear in commitment lists by default, and querying for them requires elevated permissions.
	CommitmentStatusSuperseded = liquid.CommitmentStatusSuperseded
	// CommitmentStatusExpired means that the commitment is no longer being honored by the cloud because its lifetime has expired.
	// Expired commitments can be renewed by the user manually, but that involves creating a new commitment separately, such that ConfirmBy of the new commitment is equal to ExpiresAt of the old commitment.
	// Commitments in this status are obsolete, that is: They will not appear in commitment lists by default, and querying for them requires elevated permissions.
	CommitmentStatusExpired = liquid.CommitmentStatusExpired
	// CommitmentStatusDeleted means that the commitment was deleted, but has not been garbage-collected from the Limes database yet.
	// Commitments in this status are obsolete, that is: They will not appear in commitment lists by default, and querying for them requires elevated permissions.
	CommitmentStatusDeleted CommitmentStatus = "deleted"
)

// CommitmentTransferStatus is an enum containing the possible values of [Commitment.TransferStatus].
// Possible values are enumerated below.
type CommitmentTransferStatus string

const (
	// CommitmentTransferStatusNone means that the commitment is not marked for transfer.
	// This is the default value.
	CommitmentTransferStatusNone CommitmentTransferStatus = ""

	// CommitmentTransferStatusPublic means that the commitment is marked for transfer,
	// and is visible as such to all other projects.
	CommitmentTransferStatusPublic CommitmentTransferStatus = "public"

	// CommitmentTransferStatusUnlisted means that the commitment is marked for transfer,
	// but the receiver needs to know the commitment's transfer token.
	CommitmentTransferStatusUnlisted CommitmentTransferStatus = "unlisted"
)
