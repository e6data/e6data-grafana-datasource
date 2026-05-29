package grpc

import (
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestFieldTypeMapping(t *testing.T) {
	cases := map[string]data.FieldType{
		"BOOLEAN":           data.FieldTypeNullableBool,
		"INTEGER":           data.FieldTypeNullableInt32,
		"LONG":              data.FieldTypeNullableInt64,
		"DOUBLE":            data.FieldTypeNullableFloat64,
		"decimal(38,9)":     data.FieldTypeNullableFloat64,
		"DECIMAL128":        data.FieldTypeNullableFloat64,
		"TIMESTAMP":         data.FieldTypeNullableTime,
		"TIMESTAMP_TZ":      data.FieldTypeNullableTime,
		"DATE":              data.FieldTypeNullableTime,
		"varchar(255)":      data.FieldTypeNullableString,
		"ARRAY":             data.FieldTypeNullableString,
		"SOMETHING_UNKNOWN": data.FieldTypeNullableString,
	}
	for in, want := range cases {
		if got := fieldType(in); got != want {
			t.Fatalf("fieldType(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestIsTemporal(t *testing.T) {
	for _, tp := range []string{"DATE", "DATETIME", "TIMESTAMP", "TIMESTAMP_TZ"} {
		if !isTemporal(tp) {
			t.Fatalf("%s should be temporal", tp)
		}
	}
	for _, tp := range []string{"LONG", "STRING", "DOUBLE"} {
		if isTemporal(tp) {
			t.Fatalf("%s should not be temporal", tp)
		}
	}
}

func TestStrategyOther(t *testing.T) {
	if StrategyBlue.other() != StrategyGreen || StrategyGreen.other() != StrategyBlue {
		t.Fatal("strategy other() wrong")
	}
}
