// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import "github.com/sapcc/go-api-declarations/liquid"

// DomainUUID identifies a Keystone domain.
// It appears in type [DomainMetadata].
// This value is called "domain_id" in other OpenStack services, but we call it UUID instead to distinguish it from integer IDs that Limes uses internally.
//
// This type is used to distinguish domain UUIDs from other types of string values in structs and function signatures.
//
// TODO: call this DomainID instead? (i.e. do we want to be consistent with OpenStack or consistent with Limes and LIQUID?)
// TODO: if transitioning to DomainID, also rename all relevant instances of "uuid" e.g. in JSON field names
type DomainUUID = liquid.DomainUUID

// DomainMetadata contains the metadata for a domain.
// It appears in the DomainReport types of the subpackages.
type DomainMetadata struct {
	UUID DomainUUID `json:"uuid"`
	Name string     `json:"name"`
}

// ProjectUUID identifies a project known to Keystone.
// It appears in type [ProjectMetadata].
// This value is called "project_id" in other OpenStack services, but we call it UUID instead to distinguish it from integer IDs that Limes uses internally.
//
// This type is used to distinguish project UUIDs from other types of string values in structs and function signatures.
//
// TODO: call this ProjectID instead? (i.e. do we want to be consistent with OpenStack or consistent with Limes and LIQUID?)
// TODO: if transitioning to ProjectID, also rename all relevant instances of "uuid" e.g. in JSON field names
type ProjectUUID = liquid.ProjectUUID

// ProjectMetadata contains the metadata for a project.
// It appears in the ProjectReport types of the subpackages.
type ProjectMetadata struct {
	UUID ProjectUUID `json:"uuid"`
	Name string      `json:"name"`
	// The ParentUUID is the ID of the domain in case the project is not a subproject,
	// else it is the UUID of another project. This hierarchy can have multiple levels.
	ParentUUID string `json:"parent_uuid"`

	// TODO: s/DomainInfo/Domain/ for consistency with LIQUID?
	DomainInfo DomainMetadata `json:"domain"`
}
