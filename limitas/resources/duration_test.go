// SPDX-FileCopyrightText: 2023 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"go.xyrillian.de/gg/assert"
)

func TestParseCommitmentDurationOK(t *testing.T) {
	tests := map[string]CommitmentDuration{
		"1 year":                     {Years: 1},
		"2 years":                    {Years: 2},
		"3year,5month":               {Years: 3, Months: 5},
		"   1 days  ,\t2 seconds\n,": {Days: 1, Short: 2 * time.Second},
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			actual, err := ParseCommitmentDuration(input)
			if assert.ErrEqual(t, err, nil) {
				assert.Equal(t, actual, expected)
			}
		})
	}
}

func TestParseCommitmentDurationError(t *testing.T) {
	tests := map[string]string{
		"":                `could not parse CommitmentDuration "": empty duration`,
		"0 days":          `could not parse CommitmentDuration "0 days": empty duration`,
		",,,,3 blobs":     `could not parse CommitmentDuration ",,,,3 blobs": malformed field "3 blobs"`,
		"a year,3 months": `could not parse CommitmentDuration "a year,3 months": malformed field "a year"`,
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseCommitmentDuration(input)
			assert.ErrEqual(t, err, expected)
		})
	}
}

func TestSerializeCommitmentDuration(t *testing.T) {
	tests := map[string]string{
		"1 year":                     "1 year",
		"2 years":                    "2 years",
		"3year,5month":               "3 years, 5 months",
		"   1 days  ,\t2 seconds\n,": "1 day, 2 seconds",
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			parsed, err := ParseCommitmentDuration(input)
			if assert.ErrEqual(t, err, nil) {
				assert.Equal(t, parsed.String(), expected)
			}
		})
	}
}

func TestCommitmentDurationAsMapKey(t *testing.T) {
	original := map[CommitmentDuration]uint64{
		{Years: 1}:            10,
		{Years: 2}:            20,
		{Years: 1, Months: 6}: 15,
	}

	buf, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("could not marshal map with CommitmentDuration keys: %s", err.Error())
	}

	var decoded map[CommitmentDuration]uint64
	err = json.Unmarshal(buf, &decoded)
	if err != nil {
		t.Fatalf("could not unmarshal map with CommitmentDuration keys: %s", err.Error())
	}

	if !reflect.DeepEqual(original, decoded) {
		t.Errorf("expected decoded map to equal original\n  original: %v\n  decoded:  %v", original, decoded)
	}
}
