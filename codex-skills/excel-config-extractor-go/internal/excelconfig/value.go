package excelconfig

import (
	"math"
	"strconv"
	"strings"
)

// ValueKind identifies the semantic type carried by a record value.
type ValueKind uint8

const (
	ValueNull ValueKind = iota
	ValueNumber
	ValueText
	ValueBool
)

// Value is a typed cell or record value with JSON and Excel serialization.
type Value struct {
	kind    ValueKind
	number  float64
	text    string
	boolean bool
}

// NullValue returns an explicitly missing value.
func NullValue() Value {
	return Value{kind: ValueNull}
}

// NumberValue returns a numeric value.
func NumberValue(value float64) Value {
	return Value{kind: ValueNumber, number: value}
}

// TextValue returns a text value.
func TextValue(value string) Value {
	return Value{kind: ValueText, text: value}
}

// BoolValue returns a boolean value.
func BoolValue(value bool) Value {
	return Value{kind: ValueBool, boolean: value}
}

// Kind returns the value's semantic type.
func (v Value) Kind() ValueKind {
	return v.kind
}

// IsNull reports whether the value is missing.
func (v Value) IsNull() bool {
	return v.kind == ValueNull
}

// AsNumber converts numeric, numeric text, and boolean values to float64.
func (v Value) AsNumber() (float64, bool) {
	switch v.kind {
	case ValueNumber:
		return v.number, true
	case ValueBool:
		if v.boolean {
			return 1, true
		}
		return 0, true
	case ValueText:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v.text), 64)
		if err != nil {
			return 0, false
		}
		return parsed, true
	default:
		return 0, false
	}
}

// String returns a user-readable string representation.
func (v Value) String() string {
	switch v.kind {
	case ValueNumber:
		return formatNumber(v.number)
	case ValueText:
		return v.text
	case ValueBool:
		if v.boolean {
			return "TRUE"
		}
		return "FALSE"
	default:
		return ""
	}
}

// Interface returns the value suitable for excelize SetCellValue.
func (v Value) Interface() any {
	switch v.kind {
	case ValueNumber:
		return v.number
	case ValueText:
		return v.text
	case ValueBool:
		return v.boolean
	default:
		return nil
	}
}

func formatNumber(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NA"
	case math.IsInf(value, 1):
		return "Inf"
	case math.IsInf(value, -1):
		return "-Inf"
	default:
		return strconv.FormatFloat(value, 'g', 12, 64)
	}
}

func parseFloat(value string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(value), 64)
}
