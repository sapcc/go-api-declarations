// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

// Package resourcesv2 contains the resource API portion of the [Limes v2 API].
// Please refer to the documentation there for foundational definitions, how the API works in general, and how this specification is structured.
//
// # Endpoint: GET /v2/resources/info
//
// Returns information about the cluster's resources, potentially limited to those resources that are accessible within the authenticated scope:
// A project-scoped token will receive information about all resources available in that project.
// A domain-scoped token will receive information about all resources available in at least one project of that domain.
// A cloud-admin token will receive information about all resources.
// A domain-scoped token can be reduced to the scope of a project by specifying a project_uuid query parameter.
// A cloud-admin token can be reduced to the scope of a domain or project by specifying a domain_uuid or project_uuid query parameter.
//   - On success, the response body payload will be of type [InfoReport].
//
// # Endpoint: GET /v2/resources/cluster
//
// Returns the latest state of all dynamic resource data for the whole cluster.
// This path is only available to users with cloud-admin token.
//   - On success, the response body payload will be of type [ClusterGetResponse].
//
// # Endpoint: GET /v2/resources/domains(/:domain_uuid)?
//
// Returns the latest state of all dynamic resource data for one or many domains.
// A project-scoped token cannot access this path.
// A domain-scoped token can only access this path, if its domain_uuid is set in the URL parameter.
// A cloud-admin token can receive data for requests with and without domain_uuid.
//   - On success, the response body payload will be of type [DomainGetResponse].
//
// # Endpoint: GET /v2/resources/projects(/:project_uuid)?
//
// Returns the latest state of all dynamic resource data for one or many projects.
// A project-scoped token can only access this path, if its project_uuid is set in the URL parameter.
// A domain-scoped token can only access this path, if a project_uuid from its domain is set in the URL parameter or when a domain_uuid query parameter is set.
// A cloud-admin token can receive data for requests with and without project_uuid/ domain_uuid.
//   - On success, the response body payload will be of type [ProjectGetResponse].
//
// # Endpoint: PATCH /v2/resources/:service_type/:resource_name/projects/:project_uuid
//
// Updates the user-specified resource values for a project, if permissions allow.
// A project-scoped token can only access this path, if its project_uuid is set in the URL parameter - but the max_quota parameter is unavailable.
// A domain-scoped token can only access this path, if a project_uuid from its domain is set in the URL parameter - with max_quota allowed.
// A cloud-admin token can always access this path.
//   - The request body payload must be of type [ProjectResourcePatchRequest].
//   - On success, status code 204 (No Content) will be returned.
//
// # Endpoint: GET /v2/resources/availability
//
// Returns information about the cluster-wide capacities available to be consumed by resource and availability zone.
// Available capacity is defined as capacity minus allocation, where allocation is the sum of all usages plus unused committed capacity.
// The report will clamp the available capacity at 0, even when there is a reporting mismatch and allocation exceeds capacity.
// For resources with a flat topology, the report will contain a single entry with the pseudo-AZ "any".
// A project-scoped token will receive information about all resources available in that project.
// A domain-scoped token will receive information about all resources available in at least one project of that domain.
// A cloud-admin token will receive information about all resources.
//   - On success, the response body payload will be of type [AvailabilityReport].
//
// # Endpoint: GET /v2/resources/commitments
//
// Returns information about multiple commitments.
// A project-scoped token can only access this path, if its project_uuid is set in the query parameter or when public=true.
// A domain-scoped token can only access this path, if a project_uuid from his domain or its domain_uuid is set in the query parameter or when public=true.
// A cloud-admin token can receive data for all filters.
//   - Takes query parameters as defined in [CommitmentListOptions].
//   - On success, the response body payload will be of type [CommitmentList].
//
// # Endpoint: GET /v2/resources/commitments/:uuid
//
// Returns information about multiple commitments.
// A project-scoped token can only access this path, if a commitment_uuid from his project is set in the URL parameter.
// A domain-scoped token can only access this path, if a commitment_uuid from his domain is set in the URL parameter.
// A cloud-admin token can receive data for any commitment_uuid.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: POST /v2/resources/commitments/new
//
// Creates a new commitment (or performs a dry run of a commitment creation request).
//   - The request body payload must be of type [CommitmentRequest].
//   - On success, status code 201 (Created) will be returned, including for dry runs.
//   - On success, the response body payload will be of type [Commitment].
//   - Errors caused by insufficient committable capacity will be marked with status code 409 (Conflict) and might have a Retry-After header.
//
// # Endpoint: PATCH /v2/resources/commitments/:uuid
//
// Alters properties of an existing commitment according to the given body, if permissions allow.
//   - The request body payload must be of type [CommitmentPatchRequest].
//   - On success, status code 202 (Accepted) will be returned.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: POST /v2/resources/commitments/:uuid/split
//
// Splits an existing commitment into two or more commitments according to the given body, if permissions allow.
//   - The request body payload must be of type [CommitmentSplitRequest].
//   - On success, status code 201 (Created) will be returned.
//   - On success, the response body payload will be of type [CommitmentList].
//
// # Endpoint: POST /v2/resources/commitments/merge
//
// Merges two or more existing commitments according to the given body, if permissions allow.
//   - The request body payload must be of type [CommitmentMergeRequest].
//   - On success, status code 201 (Created) will be returned.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: POST /v2/resources/commitments/:uuid/convert
//
// Converts a commitment of one resource to another resource according to the given body, if permissions allow.
// The available conversions are retrievable via GET /v2/resources/info.
//   - The request body payload must be of type [CommitmentConvertRequest].
//   - On success, status code 202 (Accepted) will be returned.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: POST /v2/resources/commitments/:uuid/renew
//
// Creates a new commitment for the time when the old one will expire, if permissions allow.
//   - The request body payload must be of type [CommitmentRenewRequest].
//   - On success, status code 201 (Created) will be returned.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: POST /v2/resources/commitments/:uuid/receive
//
// Receives a commitment or a part of it in the specified target project, if permissions allow.
//   - If the given token is a scoped to the source project, no transfer_token has to be supplied.
//   - The request body payload must be of type [CommitmentReceiveRequest].
//   - On success, status code 201 (Created) will be returned.
//   - On success, the response body payload will be of type [Commitment].
//
// # Endpoint: DELETE /v2/resources/commitments/:uuid
//
// Deletes the specified commitment.
// A project-scoped token can only access this path, if a commitment_uuid from his project is set in the URL parameter.
// A domain-scoped token can only access this path, if a commitment_uuid from his domain is set in the URL parameter.
// A cloud-admin token can delete any commitment_uuid.
// For project- and domain-scoped tokens, the commitment needs to be deletable - meaning maximum 24 hours old and not yet transferred.
//   - On success, status code 204 (No Content) will be returned.
//
// [Limes v2 API]: https://pkg.go.dev/github.com/sapcc/go-api-declarations/limitas
package resourcesv2

import "github.com/sapcc/go-api-declarations/liquid"

// CommitmentUUID identifies a commitment.
// This type is used to distinguish commitment UUIDs from other types of string values in structs and function signatures.
type CommitmentUUID = liquid.CommitmentUUID
