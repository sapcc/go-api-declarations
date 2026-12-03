// SPDX-FileCopyrightText: 2026 SAP SE or an SAP affiliate company
// SPDX-License-Identifier: Apache-2.0

package limitas

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"time"

	. "go.xyrillian.de/gg/option"
)

// RFC3339EncodedTime is a time.Time that marshals into JSON as RFC3339 timestamp.
type RFC3339EncodedTime struct {
	time.Time
}

// MarshalJSONTo implements the [json.MarshalerTo] interface.
func (t RFC3339EncodedTime) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, t.UTC().Format(time.RFC3339))
}

// UnmarshalJSONFrom implements the [json.UnmarshalerFrom] interface.
func (t *RFC3339EncodedTime) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	err := json.UnmarshalDecode(dec, &s)
	if err != nil {
		return err
	}
	t.Time, err = time.Parse(time.RFC3339, s)
	return err
}

// RFC3339NanoEncodedTime is a time.Time that marshals into JSON as RFC3339Nano timestamp.
type RFC3339NanoEncodedTime struct {
	time.Time
}

// IntoRFC3339EncodedTime converts a time.Time to an RFC3339EncodedTime.
func IntoRFC3339EncodedTime(t time.Time) RFC3339EncodedTime {
	return RFC3339EncodedTime{Time: t}
}

// FromRFC3339EncodedTime converts an RFC3339EncodedTime to a time.Time.
func FromRFC3339EncodedTime(t RFC3339EncodedTime) time.Time {
	return t.Time
}

// MarshalJSONTo implements the [json.MarshalerTo] interface.
func (t RFC3339NanoEncodedTime) MarshalJSONTo(enc *jsontext.Encoder) error {
	return json.MarshalEncode(enc, t.UTC().Format(time.RFC3339Nano))
}

// UnmarshalJSONFrom implements the [json.UnmarshalerFrom] interface.
func (t *RFC3339NanoEncodedTime) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	var s string
	err := json.UnmarshalDecode(dec, &s)
	if err != nil {
		return err
	}
	t.Time, err = time.Parse(time.RFC3339Nano, s)
	return err
}

// Uint64OrNegativeOne has all values of a uint64 and -1.
// All values < -1 will fail parsing.
type Uint64OrNegativeOne Option[uint64]

// UnmarshalJSONFrom implements the [json.UnmarshalerFrom] interface.
func (t *Uint64OrNegativeOne) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() != jsontext.KindNumber {
		return fmt.Errorf("expected a number token for Uint64OrNegativeOne, but got a %s token", dec.PeekKind())
	}
	token, err := dec.ReadToken()
	if err != nil {
		return err
	}

	// option 1: uint64
	positiveValue, err := token.Uint()
	if err == nil {
		*t = Uint64OrNegativeOne(Some(positiveValue))
		return nil
	}

	// option 2: -1 (and technically -0 is also allowed)
	negativeValue, err := token.Int()
	if err != nil {
		return err
	}
	if negativeValue == 0 {
		*t = Uint64OrNegativeOne(Some(uint64(negativeValue)))
		return nil
	}
	if negativeValue < -1 {
		return fmt.Errorf("Uint64OrNegativeOne must be >= -1 (was %d)", negativeValue)
	}
	*t = Uint64OrNegativeOne(None[uint64]())
	return nil
}

// MarshalJSONTo implements the [json.MarshalerTo] interface.
func (t Uint64OrNegativeOne) MarshalJSONTo(enc *jsontext.Encoder) error {
	if value, ok := t.AsOption().Unpack(); ok {
		return json.MarshalEncode(enc, value)
	}
	return enc.WriteToken(jsontext.Int(-1))
}

// AsOption converts the value to an Option[uint64]:
// None represents "infinite / no limit" (-1 on the wire).
func (t Uint64OrNegativeOne) AsOption() Option[uint64] {
	return Option[uint64](t)
}

var (
	_ json.MarshalerTo     = RFC3339EncodedTime{}
	_ json.UnmarshalerFrom = &RFC3339EncodedTime{}
	_ json.MarshalerTo     = RFC3339NanoEncodedTime{}
	_ json.UnmarshalerFrom = &RFC3339EncodedTime{}
	_ json.MarshalerTo     = Uint64OrNegativeOne{}
	_ json.UnmarshalerFrom = &Uint64OrNegativeOne{}
)
