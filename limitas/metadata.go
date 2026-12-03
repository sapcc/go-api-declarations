// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

// DomainMetadata contains the metadata for a domain.
// It appears in types [resourcesv2.DomainReport] and [ratesv2.DomainReport].
type DomainMetadata struct {
	UUID DomainUUID `json:"uuid"`
	Name string     `json:"name"`
}

// ProjectMetadata contains the metadata for a project.
// It appears in types [resourcesv2.ProjectReport] and [ratesv2.ProjectReport].
type ProjectMetadata struct {
	UUID ProjectUUID `json:"uuid"`
	Name string      `json:"name"`
	// The ParentUUID is the ID of the domain in case the project is not a subproject,
	// else it is the UUID of another project. This hierarchy can have multiple levels.
	ParentUUID string `json:"parent_uuid"`

	// TODO: s/DomainInfo/Domain/ for consistency with LIQUID?
	DomainInfo DomainMetadata `json:"domain"`
}
