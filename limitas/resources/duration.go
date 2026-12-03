// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package resourcesv2

import (
	"database/sql/driver"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CommitmentDuration is the parsed representation of a commitment duration.
//
// The behavior of this type is similar to [time.Duration] or [limitas.Window] for short durations
// (which are commonly used in automated tests for convenience and clarity),
// but also allows large durations with calendar-compatible calculations
// (e.g. "1y" is actually one year and not just 365 days).
type CommitmentDuration struct {
	Years  uint
	Months uint
	Days   uint
	Short  time.Duration // represents durations of hours, minutes and seconds
}

var cdTokenRx = regexp.MustCompile(`^([0-9]*)\s*(second|minute|hour|day|month|year)s?$`)

// ParseCommitmentDuration parses the string representation of a CommitmentDuration.
// Acceptable inputs include "5 hours" and "1year,2 \t months,  3days".
func ParseCommitmentDuration(input string) (CommitmentDuration, error) {
	var result CommitmentDuration
	for field := range strings.SplitSeq(input, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		match := cdTokenRx.FindStringSubmatch(field)
		if match == nil {
			return CommitmentDuration{}, fmt.Errorf("could not parse CommitmentDuration %q: malformed field %q", input, field)
		}
		amount, err := strconv.ParseUint(match[1], 10, 16) // 65536 days/months/years ought to be enough for everybody :)
		if err != nil {
			return CommitmentDuration{}, fmt.Errorf("could not parse CommitmentDuration %q: malformed field %q", input, field)
		}
		switch match[2] {
		case "second":
			result.Short += time.Duration(amount) * time.Second
		case "minute":
			result.Short += time.Duration(amount) * time.Minute
		case "hour":
			result.Short += time.Duration(amount) * time.Hour
		case "day":
			result.Days += uint(amount)
		case "month":
			result.Months += uint(amount)
		case "year":
			result.Years += uint(amount)
		}
	}

	if result.Years == 0 && result.Months == 0 && result.Days == 0 && result.Short == 0 {
		return CommitmentDuration{}, fmt.Errorf("could not parse CommitmentDuration %q: empty duration", input)
	}
	return result, nil
}

// String returns the canonical string representation of this duration.
func (d CommitmentDuration) String() string {
	var fields []string
	format := func(amount uint, unit string) {
		switch amount {
		case 0:
			return
		case 1:
			fields = append(fields, "1 "+unit)
		default:
			fields = append(fields, fmt.Sprintf("%d %ss", amount, unit))
		}
	}

	format(d.Years, "year")
	format(d.Months, "month")
	format(d.Days, "day")
	duration := d.Short

	hours := duration / time.Hour
	duration -= hours * time.Hour //nolint:durationcheck // false positive
	format(uint(hours), "hour")

	minutes := duration / time.Minute
	duration -= minutes * time.Minute //nolint:durationcheck // false positive
	format(uint(minutes), "minute")

	format(uint(duration/time.Second), "second")
	return strings.Join(fields, ", ")
}

// AddTo adds this duration to the given time.
func (d CommitmentDuration) AddTo(t time.Time) time.Time {
	if d.Years > math.MaxInt {
		panic(fmt.Sprintf("overflow on conversion from uint -> int for CommitmentDuration.Years = %d", d.Years))
	}
	if d.Months > math.MaxInt {
		panic(fmt.Sprintf("overflow on conversion from uint -> int for CommitmentDuration.Months = %d", d.Months))
	}
	if d.Days > math.MaxInt {
		panic(fmt.Sprintf("overflow on conversion from uint -> int for CommitmentDuration.Days = %d", d.Days))
	}
	return t.AddDate(int(d.Years), int(d.Months), int(d.Days)).Add(d.Short)
}

// MarshalJSONTo implements the [json.MarshalerTo] interface.
func (d CommitmentDuration) MarshalJSONTo(enc *jsontext.Encoder) error {
	return enc.WriteToken(jsontext.String(d.String()))
}

// UnmarshalJSONFrom implements the [json.UnmarshalerFrom] interface.
func (d *CommitmentDuration) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	err := json.UnmarshalDecode(dec, &s)
	if err != nil {
		return err
	}
	*d, err = ParseCommitmentDuration(s)
	return err
}

var (
	// prove interface implementations
	_ json.MarshalerTo     = CommitmentDuration{}
	_ json.UnmarshalerFrom = &CommitmentDuration{}
)

// MarshalText implements the encoding.TextMarshaler interface.
func (d CommitmentDuration) MarshalText() (text []byte, err error) {
	return []byte(d.String()), nil
}

// UnmarshalText implements the encoding.TextUnmarshaler interface.
func (d *CommitmentDuration) UnmarshalText(text []byte) (err error) {
	*d, err = ParseCommitmentDuration(string(text))
	return err
}

// Scan implements the sql.Scanner interface.
func (d *CommitmentDuration) Scan(src any) (err error) {
	var srcString string
	switch src := src.(type) {
	case string:
		srcString = src
	case []byte:
		srcString = string(src)
	case nil:
		srcString = ""
	default:
		return fmt.Errorf("cannot scan value of type %T into type CommitmentDuration", src)
	}

	*d, err = ParseCommitmentDuration(srcString)
	return err
}

// Value implements the sql/driver.Valuer interface.
func (d CommitmentDuration) Value() (driver.Value, error) {
	return driver.Value(d.String()), nil
}
