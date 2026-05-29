package grpc

import (
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// fieldType maps an e6data engine type name (as reported in result metadata) to
// a nullable Grafana field type. Every column is nullable because the engine can
// return NULLs in any column.
//
// DECIMAL128 maps to float64 with a documented precision caveat (Grafana frames
// have no native decimal type); the raw scaled value is preserved in the decoder
// and could instead be surfaced as a string if exactness matters more than
// arithmetic — see docs/query-execution.md.
func fieldType(engineType string) data.FieldType {
	switch normalizeType(engineType) {
	case "BOOLEAN", "BOOL":
		return data.FieldTypeNullableBool
	case "INTEGER", "INT", "INT32":
		return data.FieldTypeNullableInt32
	case "LONG", "BIGINT", "INT64":
		return data.FieldTypeNullableInt64
	case "FLOAT", "DOUBLE", "REAL", "DECIMAL128", "DECIMAL", "NUMERIC":
		return data.FieldTypeNullableFloat64
	case "DATE", "DATETIME", "TIMESTAMP", "TIMESTAMP_TZ", "TIMESTAMPTZ":
		return data.FieldTypeNullableTime
	default:
		// STRING/VARCHAR/CHAR/BINARY/ARRAY/MAP/STRUCT/INT96/NULL and anything
		// unrecognized render as strings.
		return data.FieldTypeNullableString
	}
}

// isTemporal reports whether the engine type is a date/time type (needs epoch
// conversion in the decoder).
func isTemporal(engineType string) bool {
	switch normalizeType(engineType) {
	case "DATE", "DATETIME", "TIMESTAMP", "TIMESTAMP_TZ", "TIMESTAMPTZ":
		return true
	default:
		return false
	}
}

// normalizeType upper-cases and strips any parameterization, e.g.
// "decimal(38,9)" -> "DECIMAL", "varchar(255)" -> "VARCHAR".
func normalizeType(t string) string {
	t = strings.ToUpper(strings.TrimSpace(t))
	if i := strings.IndexByte(t, '('); i >= 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}
