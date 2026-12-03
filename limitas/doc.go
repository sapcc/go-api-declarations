// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

// Package apiv2 contains the specification for the v2 API of [Limes], an OpenStack service for managing quotas as well as usage and capacity data.
//
// # Concepts
//
// TODO: copy this section from v1 API and/or the LIQUID API when the API is finished
//
// # API structure
//
// The Limes v2 API is structured as a REST-like HTTP API akin to those of the various OpenStack services.
// Like with any other OpenStack API, clients authenticate by providing their [Keystone token] in the HTTP header "X-Auth-Token".
// Requests without a valid token will be rejected with status 401 (Unauthorized).
// Requests with a valid token that confers insufficient access will be rejected with status 403 (Forbidden).
//
// Some endpoints will provide different information based on the scope of the token, as documented in the section for the respective endpoint.
// In this context, a "cloud-admin token" refers to whatever scope the administrator of the respective OpenStack has designated as cloud-admin scope.
// This may either mean a system-scoped token, or a token scoped to a certain well-known cloud-admin project.
//
// Each individual endpoint is documented in a section of this docstring whose title starts with "Endpoint:".
// Unless noted otherwise, a liquid must implement all documented endpoints.
// The full URL of the endpoint is obtained by appending the subpath from the section header to Limes's base URL from the Keystone service catalog.
//
// The documentation for an endpoint may refer to a request body being expected or a response body being generated on success.
// In all such cases, the request or response body will be encoded as "Content-Type: application/json".
// The structure of the payload must conform to how the referenced Go type would be serialized by the Go standard library's "encoding/json" package.
// All request body fields that are not tagged with omitempty or omitzero must be present in the JSON object;
// omitting a required field will result in a 400 (Bad Request) error.
//
// When producing a successful response, the status code shall be 200 (OK) unless noted otherwise.
// When producing an error response (with a status code between 400 and 599), the liquid shall include a response body of "Content-Type: text/plain" to indicate the error.
//
// # Common query arguments
//
// TODO: fill when implemented
//
// # Endpoints
//
// TODO: explain that endpoints are documented in the subpackages
//
// [Keystone token]: https://docs.openstack.org/api-ref/identity/v3/index.html#password-authentication-with-scoped-authorization
// [Limes]: https://github.com/sapcc/limes
package limitas

import "github.com/sapcc/go-api-declarations/liquid"

// Area identifies a set of services.
// Each service must belong to exactly one area.
// This classification can be used to filter reports (see [GenericReportOpts]), or to organize UIs displaying data for several services.
//
// This type is used to distinguish area names from other types of string values in structs and function signatures.
//
// TODO: rename to AreaName for consistency?
type Area string

// ServiceType identifies a backend service that can have resources or rates.
//
// This type is used to distinguish service types from other types of string values in structs and function signatures.
//
// TODO: not congruent with the "service type" field from the Keystone catalog anymore -> rename to ServiceName for consistency?
// TODO: if renaming, then also fix all instances of "service type" within prose (except where actually refering to the Keystone service catalog)
type ServiceType string

// CategoryName identifies a category, that is: a set of resources and rates within a service.
// Each resource and rate must belong to exactly one category.
// This classification can be used to filter reports (see [GenericReportOpts]), or to organize UIs displaying data for several services.
//
// This type is used to distinguish category names from other types of string values in structs and function signatures.
type CategoryName = liquid.CategoryName

// ResourceName identifies a resource within a service.
//
// This type is used to distinguish resource names from other types of string values in structs and function signatures.
type ResourceName = liquid.ResourceName

// RateName identifies a rate within a service.
//
// This type is used to distinguish rate names from other types of string values in structs and function signatures.
type RateName = liquid.RateName

// DomainUUID identifies a Keystone domain.
// It appears in type [DomainMetadata].
// Values of this type are called "domain_id" in other OpenStack services, but we call it UUID instead to distinguish it from integer IDs that Limes uses internally.
//
// This type is used to distinguish domain UUIDs from other types of string values in structs and function signatures.
//
// TODO: call this DomainID instead? (i.e. do we want to be consistent with OpenStack or consistent with Limes and LIQUID?)
// TODO: if transitioning to DomainID, also rename all relevant instances of "uuid" e.g. in JSON field names
type DomainUUID string

// ProjectUUID identifies a project known to Keystone.
// It appears in type [ProjectMetadata].
// Values of this type are called "project_id" in other OpenStack services, but we call it UUID instead to distinguish it from integer IDs that Limes uses internally.
//
// This type is used to distinguish project UUIDs from other types of string values in structs and function signatures.
//
// TODO: call this ProjectID instead? (i.e. do we want to be consistent with OpenStack or consistent with Limes and LIQUID?)
// TODO: if transitioning to ProjectID, also rename all relevant instances of "uuid" e.g. in JSON field names
type ProjectUUID = liquid.ProjectUUID

// TODO: switch all json:"..." tags from snake_case to camelCase for consistency with LIQUID
