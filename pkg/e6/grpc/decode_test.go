package grpc

import (
	"encoding/binary"
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/vector"
)

func metaBlob(rowCount int64, fields [][4]string) []byte {
	var b []byte
	b = binary.BigEndian.AppendUint64(b, uint64(rowCount))
	b = binary.BigEndian.AppendUint32(b, uint32(len(fields)))
	for _, f := range fields {
		for _, s := range f {
			b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
			b = append(b, []byte(s)...)
		}
	}
	return b
}

func TestParseResultMetadata(t *testing.T) {
	blob := metaBlob(42, [][4]string{
		{"id", "LONG", "", ""},
		{"ts", "TIMESTAMP", "+05:30", "yyyy-MM-dd"},
	})
	schema, err := parseResultMetadata(blob)
	if err != nil {
		t.Fatal(err)
	}
	if schema.RowCount != 42 || len(schema.Columns) != 2 {
		t.Fatalf("unexpected schema %+v", schema)
	}
	if schema.Columns[0].Name != "id" || schema.Columns[0].EngineType != "LONG" {
		t.Fatalf("col0 wrong: %+v", schema.Columns[0])
	}
	if schema.Columns[1].Zone != "+05:30" || schema.Columns[1].Format != "yyyy-MM-dd" {
		t.Fatalf("col1 zone/format wrong: %+v", schema.Columns[1])
	}
}

func TestParseResultMetadataTruncated(t *testing.T) {
	if _, err := parseResultMetadata([]byte{0x00, 0x01}); err == nil {
		t.Fatal("expected error for truncated metadata")
	}
}

// dec128 builds a 16-byte big-endian two's-complement representation.
func dec128(unscaled int64) []byte {
	n := big.NewInt(unscaled)
	b := make([]byte, 16)
	if unscaled >= 0 {
		ub := n.Bytes()
		copy(b[16-len(ub):], ub)
	} else {
		mod := new(big.Int).Lsh(big.NewInt(1), 128)
		ub := new(big.Int).Add(mod, n).Bytes()
		copy(b[16-len(ub):], ub)
	}
	return b
}

func TestDecimal128ToFloat(t *testing.T) {
	cases := []struct {
		unscaled int64
		scale    int32
		want     float64
	}{
		{12345, 2, 123.45},
		{-12345, 2, -123.45},
		{1, 0, 1},
		{0, 9, 0},
		{1000000000000000000, 9, 1e9},
	}
	for _, c := range cases {
		got := decimal128ToFloat(dec128(c.unscaled), c.scale)
		if math.Abs(got-c.want) > 1e-6 {
			t.Fatalf("decimal128(%d, scale=%d) = %v, want %v", c.unscaled, c.scale, got, c.want)
		}
	}
}

func TestMicrosToTime(t *testing.T) {
	// 2026-05-29T12:00:00Z in epoch micros.
	utc := time.Date(2026, 5, 29, 12, 0, 0, 0, time.UTC)
	micros := utc.UnixMicro()

	got := microsToTime(micros, "")
	if !got.Equal(utc) {
		t.Fatalf("UTC: got %v want %v", got, utc)
	}

	gotTZ := microsToTime(micros, "+05:30")
	if !gotTZ.Equal(utc) {
		t.Fatalf("instant must be preserved across zones: %v vs %v", gotTZ, utc)
	}
	if _, off := gotTZ.Zone(); off != 5*3600+30*60 {
		t.Fatalf("expected +05:30 offset, got %d seconds", off)
	}
}

func TestParseZoneOffset(t *testing.T) {
	if parseZoneOffset("") != nil || parseZoneOffset("UTC") != nil || parseZoneOffset("Z") != nil {
		t.Fatal("empty/UTC/Z should yield nil location")
	}
	loc := parseZoneOffset("-08:00")
	if loc == nil {
		t.Fatal("expected location for -08:00")
	}
	_, off := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Zone()
	if off != -8*3600 {
		t.Fatalf("expected -8h, got %d", off)
	}
}

func TestVectorValueTypes(t *testing.T) {
	// LONG column, 3 rows, row 1 is NULL.
	long := &vector.Vector{
		Size:       3,
		VectorType: vector.VectorTypeLONG,
		NullSet:    []bool{false, true, false},
		Data:       &vector.Data{Int64Data: &vector.Int64Data{Data: []int64{10, 0, 30}}},
	}
	if v, _ := vectorValue(long, "LONG", 0); v.(int64) != 10 {
		t.Fatalf("row0 = %v", v)
	}
	if v, _ := vectorValue(long, "LONG", 1); v != nil {
		t.Fatalf("row1 should be NULL, got %v", v)
	}
	if v, _ := vectorValue(long, "LONG", 2); v.(int64) != 30 {
		t.Fatalf("row2 = %v", v)
	}

	// STRING column.
	str := &vector.Vector{
		Size:       2,
		VectorType: vector.VectorTypeSTRING,
		Data:       &vector.Data{VarcharData: &vector.VarcharData{Data: []string{"a", "b"}}},
	}
	if v, _ := vectorValue(str, "STRING", 1); v.(string) != "b" {
		t.Fatalf("string row1 = %v", v)
	}

	// DECIMAL128 column.
	dec := &vector.Vector{
		Size:       1,
		VectorType: vector.VectorTypeDECIMAL128,
		Data:       &vector.Data{Decimal128Data: &vector.Decimal128Data{Data: [][]byte{dec128(98765)}, Scale: 3}},
	}
	if v, _ := vectorValue(dec, "DECIMAL128", 0); math.Abs(v.(float64)-98.765) > 1e-6 {
		t.Fatalf("decimal row0 = %v", v)
	}

	// TIMESTAMP column via TimeData (epoch micros).
	utc := time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)
	ts := &vector.Vector{
		Size:       1,
		VectorType: vector.VectorTypeTIMESTAMP,
		Data:       &vector.Data{TimeData: &vector.TimeData{Data: []int64{utc.UnixMicro()}}},
	}
	if v, _ := vectorValue(ts, "TIMESTAMP", 0); !v.(time.Time).Equal(utc) {
		t.Fatalf("timestamp row0 = %v", v)
	}

	// Constant BOOLEAN vector broadcasts a single value.
	cst := &vector.Vector{
		Size:             3,
		VectorType:       vector.VectorTypeBOOLEAN,
		IsConstantVector: true,
		Data:             &vector.Data{BoolConstantData: &vector.BoolConstantData{Data: true}},
	}
	for row := 0; row < 3; row++ {
		if v, _ := vectorValue(cst, "BOOLEAN", row); v.(bool) != true {
			t.Fatalf("constant bool row%d = %v", row, v)
		}
	}
}

func TestVectorValueRemainingTypes(t *testing.T) {
	ts := time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)

	bool32 := &vector.Vector{VectorType: vector.VectorTypeBOOLEAN, Data: &vector.Data{BoolData: &vector.BoolData{Data: []bool{true, false}}}}
	if v, _ := vectorValue(bool32, "BOOLEAN", 0); v.(bool) != true {
		t.Fatalf("bool = %v", v)
	}
	i32 := &vector.Vector{VectorType: vector.VectorTypeINTEGER, Data: &vector.Data{Int32Data: &vector.Int32Data{Data: []int32{7}}}}
	if v, _ := vectorValue(i32, "INTEGER", 0); v.(int32) != 7 {
		t.Fatalf("int32 = %v", v)
	}
	f32 := &vector.Vector{VectorType: vector.VectorTypeFLOAT, Data: &vector.Data{Float32Data: &vector.Float32Data{Data: []float64{1.5}}}}
	if v, _ := vectorValue(f32, "FLOAT", 0); v.(float64) != 1.5 {
		t.Fatalf("float32 = %v", v)
	}
	f64 := &vector.Vector{VectorType: vector.VectorTypeDOUBLE, Data: &vector.Data{Float64Data: &vector.Float64Data{Data: []float64{2.5}}}}
	if v, _ := vectorValue(f64, "DOUBLE", 0); v.(float64) != 2.5 {
		t.Fatalf("float64 = %v", v)
	}
	dateV := &vector.Vector{VectorType: vector.VectorTypeDATE, Data: &vector.Data{DateData: &vector.DateData{Data: []int64{ts.UnixMicro()}}}}
	if v, _ := vectorValue(dateV, "DATE", 0); !v.(time.Time).Equal(ts) {
		t.Fatalf("date = %v", v)
	}
	// LONG carrying a temporal (engine type TIMESTAMP) is converted to time.
	longTs := &vector.Vector{VectorType: vector.VectorTypeLONG, Data: &vector.Data{Int64Data: &vector.Int64Data{Data: []int64{ts.UnixMicro()}}}}
	if v, _ := vectorValue(longTs, "TIMESTAMP", 0); !v.(time.Time).Equal(ts) {
		t.Fatalf("long-as-timestamp = %v", v)
	}
	// nil vector / nil data
	if v, _ := vectorValue(nil, "LONG", 0); v != nil {
		t.Fatal("nil vector should yield nil")
	}
}

func TestConstantVectors(t *testing.T) {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cases := []struct {
		name string
		v    *vector.Vector
		eng  string
		want any
	}{
		{"null", &vector.Vector{IsConstantVector: true, Data: &vector.Data{NullConstantData: &vector.NullConstantData{}}}, "STRING", nil},
		{"numeric", &vector.Vector{IsConstantVector: true, Data: &vector.Data{NumericConstantData: &vector.NumericConstantData{Data: 5}}}, "LONG", int64(5)},
		{"numericTemporal", &vector.Vector{IsConstantVector: true, Data: &vector.Data{NumericConstantData: &vector.NumericConstantData{Data: ts.UnixMicro()}}}, "TIMESTAMP", ts},
		{"decimal", &vector.Vector{IsConstantVector: true, Data: &vector.Data{NumericDecimalConstantData: &vector.NumericDecimalConstantData{Data: 1.25}}}, "DOUBLE", 1.25},
		{"dec128", &vector.Vector{IsConstantVector: true, Data: &vector.Data{NumericDecimal128ConstantData: &vector.NumericDecimal128ConstantData{Data: dec128(250), Scale: 2}}}, "DECIMAL128", 2.5},
		{"date", &vector.Vector{IsConstantVector: true, Data: &vector.Data{DateConstantData: &vector.DateConstantData{Data: ts.UnixMicro()}}}, "DATE", ts},
		{"varchar", &vector.Vector{IsConstantVector: true, Data: &vector.Data{VarcharConstantData: &vector.VarcharConstantData{Data: "hi"}}}, "STRING", "hi"},
	}
	for _, c := range cases {
		got, err := vectorValue(c.v, c.eng, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if tm, ok := c.want.(time.Time); ok {
			if !got.(time.Time).Equal(tm) {
				t.Fatalf("%s: got %v want %v", c.name, got, tm)
			}
			continue
		}
		if got != c.want {
			t.Fatalf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestVectorLen(t *testing.T) {
	cases := []*vector.Vector{
		{Data: &vector.Data{BoolData: &vector.BoolData{Data: make([]bool, 3)}}},
		{Data: &vector.Data{Int32Data: &vector.Int32Data{Data: make([]int32, 3)}}},
		{Data: &vector.Data{Float64Data: &vector.Float64Data{Data: make([]float64, 3)}}},
		{Data: &vector.Data{VarcharData: &vector.VarcharData{Data: make([]string, 3)}}},
		{Data: &vector.Data{TimeData: &vector.TimeData{Data: make([]int64, 3)}}},
		{Data: &vector.Data{Decimal128Data: &vector.Decimal128Data{Data: make([][]byte, 3)}}},
		{Data: &vector.Data{DateData: &vector.DateData{Data: make([]int64, 3)}}},
	}
	for i, v := range cases {
		if got := vectorLen(v); got != 3 {
			t.Fatalf("case %d vectorLen = %d, want 3", i, got)
		}
	}
	if vectorLen(nil) != 0 {
		t.Fatal("nil vectorLen should be 0")
	}
	cst := &vector.Vector{Size: 5, IsConstantVector: true, Data: &vector.Data{BoolConstantData: &vector.BoolConstantData{}}}
	if vectorLen(cst) != 5 {
		t.Fatal("constant vectorLen should be Size")
	}
}

func TestRowCount(t *testing.T) {
	c := &vector.Chunk{
		Size: 2,
		Vectors: []*vector.Vector{
			{Data: &vector.Data{Int64Data: &vector.Int64Data{Data: []int64{1, 2}}}},
		},
	}
	if got := rowCount(c); got != 2 {
		t.Fatalf("rowCount = %d, want 2", got)
	}
}
