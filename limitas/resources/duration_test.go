// SPDX-FileCopyrightText: 2023 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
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
		"":                `empty duration`,
		"0 days":          `empty duration`,
		",,,,3 blobs":     `malformed field "3 blobs"`,
		"a year,3 months": `malformed field "a year"`,
		"100000 years":    `integer value malformed or out of range in field "100000 years"`,
	}

	for input, expected := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseCommitmentDuration(input)
			assert.ErrEqual(t, err, fmt.Sprintf("could not parse CommitmentDuration %q: %s", input, expected))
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

func TestSerializeCommitmentDurationError(t *testing.T) {
	tests := map[CommitmentDuration]string{
		{Years: 100000}:                                       `100000 years + 0 months + 0 days + 0s`,
		{Years: 1, Months: 100000}:                            `1 years + 100000 months + 0 days + 0s`,
		{Years: 1, Months: 1, Days: 100000}:                   `1 years + 1 months + 100000 days + 0s`,
		{Years: 1, Months: 1, Days: 1, Short: -2 * time.Hour}: `1 years + 1 months + 1 days + -2h0m0s`,
	}

	for input, expected := range tests {
		t.Run(fmt.Sprintf("%#v", input), func(t *testing.T) {
			assert.Equal(t, input.String(), "")
			_, err := json.Marshal(input)
			assert.ErrEqual(t, err, regexp.MustCompile("unrepresentable value for CommitmentDuration: "+regexp.QuoteMeta(expected)+"$"))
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

func FuzzCommitmentDurationRoundtrip(f *testing.F) {
	var (
		interestingUintValues = []uint{
			0, 1 << 0, 1 << 4, 1 << 8, 1 << 12,
			1 << 16, 1 << 20, 1 << 24, 1 << 28,
			1 << 32, 1 << 36, 1 << 40, 1 << 44,
			1 << 48, 1 << 52, 1 << 56, 1 << 60,
		}
		interestingInt64Values = []int64{
			0, 1 << 0, 1 << 4, 1 << 8, 1 << 12,
			1 << 16, 1 << 20, 1 << 24, 1 << 28,
			1 << 32, 1 << 36, 1 << 40, 1 << 44,
			1 << 48, 1 << 52, 1 << 56, 1 << 60,
			-(1 << 0), -(1 << 4), -(1 << 8), -(1 << 12),
			-(1 << 16), -(1 << 20), -(1 << 24), -(1 << 28),
			-(1 << 32), -(1 << 36), -(1 << 40), -(1 << 44),
			-(1 << 48), -(1 << 52), -(1 << 56), -(1 << 60),
		}
	)
	if math.MaxUint == math.MaxUint32 {
		interestingUintValues = append(interestingUintValues,
			1<<32, 1<<36, 1<<40, 1<<44,
			1<<48, 1<<52, 1<<56, 1<<60,
		)
	}

	for _, years := range interestingUintValues {
		for _, months := range interestingUintValues {
			for _, days := range interestingUintValues {
				for _, short := range interestingInt64Values {
					f.Add(years, months, days, short)
				}
			}
		}
	}

	f.Fuzz(func(t *testing.T, years uint, months uint, days uint, duration int64) {
		// not all values of CommitmentDuration will serialize cleanly...
		input := CommitmentDuration{Years: years, Months: months, Days: days, Short: time.Duration(duration)}
		str := input.String()
		if str == "" {
			return
		}

		// ...but those that do must deserialize back to the same value
		output, err := ParseCommitmentDuration(str)
		if assert.ErrEqual(t, err, nil) {
			assert.Equal(t, output, input)
		}
	})
}
