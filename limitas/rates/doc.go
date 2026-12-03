// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

// Package ratesv2 contains the rate API portion of the [Limes v2 API].
// Please refer to the documentation there for foundational definitions, how the API works in general, and how this specification is structured.
//
// # Endpoint: GET /v2/rates/info
//
// Returns information about the cluster's rates, potentially limited to those rates that are accessible within the authenticated scope:
// A project-scoped token will receive information about all rates available in that project.
// A domain-scoped token will receive information about all rates available in at least one project of that domain.
// A cloud-admin token will receive information about all rates.
// A domain-scoped token can be reduced to the scope of a project by specifying a project_uuid query parameter.
// A cloud-admin token can be reduced to the scope of a domain or project by specifying a domain_uuid or project_uuid query parameter.
//   - On success, the response body payload will be of type [InfoReport].
//
// # Endpoint: GET /v2/rates/cluster
//
// Returns the latest state of all dynamic rate data for the whole cluster.
// This path is only available to users with cloud-admin token.
//   - On success, the response body payload will be of type [ClusterGetResponse].
//
// # Endpoint: GET /v2/rates/domains(/:domain_uuid)?
//
// Returns the latest state of all dynamic rate data for one or many domains.
// A project-scoped token cannot access this path.
// A domain-scoped token can only access this path, if its domain_uuid is set in the URL parameter.
// A cloud-admin token can receive data for requests with and without domain_uuid.
//   - On success, the response body payload will be of type [DomainGetResponse].
//
// # Endpoint: GET /v2/rates/projects(/:project_uuid)?
//
// Returns the latest state of all dynamic rate data for one or many projects.
// A project-scoped token can only access this path, if its project_uuid is set in the URL parameter.
// A domain-scoped token can only access this path, if a project_uuid from its domain is set in the URL parameter or when a domain_uuid query parameter is set.
// A cloud-admin token can receive data for requests with and without project_uuid/ domain_uuid.
//   - On success, the response body payload will be of type [ProjectGetResponse].
//
// # Endpoint: PATCH /v2/rates/:service_type/:rate_name/projects/:project_uuid
//
// Updates a project's rate limit for a single rate, if permissions allow.
//   - The request body payload must be of type [ProjectRatePatchRequest].
//   - On success, status code 204 (No Content) will be returned.
//
// [Limes v2 API]: https://pkg.go.dev/github.com/sapcc/go-api-declarations/limitas
package ratesv2
