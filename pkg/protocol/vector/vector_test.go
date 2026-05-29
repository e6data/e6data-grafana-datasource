package vector

import (
	"reflect"
	"testing"
)

// TestChunkRoundTrip validates the hand-written Thrift binary codec by encoding
// a chunk covering many types and decoding it back to an equal structure.
func TestChunkRoundTrip(t *testing.T) {
	zone := "+05:30"
	original := &Chunk{
		Size: 3,
		Vectors: []*Vector{
			{Size: 3, VectorType: VectorTypeLONG, NullSet: []bool{false, true, false},
				Data: &Data{Int64Data: &Int64Data{Data: []int64{10, 0, 30}}}},
			{Size: 3, VectorType: VectorTypeSTRING,
				Data: &Data{VarcharData: &VarcharData{Data: []string{"a", "b", "c"}}}},
			{Size: 3, VectorType: VectorTypeINTEGER,
				Data: &Data{Int32Data: &Int32Data{Data: []int32{1, 2, 3}}}},
			{Size: 3, VectorType: VectorTypeDOUBLE,
				Data: &Data{Float64Data: &Float64Data{Data: []float64{1.5, 2.5, 3.5}}}},
			{Size: 3, VectorType: VectorTypeBOOLEAN,
				Data: &Data{BoolData: &BoolData{Data: []bool{true, false, true}}}},
			{Size: 3, VectorType: VectorTypeTIMESTAMP_TZ, ZoneOffset: zone,
				Data: &Data{TimeData: &TimeData{Data: []int64{111, 222, 333}, ZoneData: []string{"+00:00", "+05:30", "-08:00"}}}},
			{Size: 3, VectorType: VectorTypeDECIMAL128,
				Data: &Data{Decimal128Data: &Decimal128Data{Data: [][]byte{{0x00, 0x30, 0x39}, {0x01}, {0xff}}, Scale: 2}}},
			{Size: 3, VectorType: VectorTypeBOOLEAN, IsConstantVector: true,
				Data: &Data{BoolConstantData: &BoolConstantData{Data: true}}},
			{Size: 3, VectorType: VectorTypeLONG, IsConstantVector: true,
				Data: &Data{NumericConstantData: &NumericConstantData{Data: 42}}},
			{Size: 3, VectorType: VectorTypeNULL, IsConstantVector: true,
				Data: &Data{NullConstantData: &NullConstantData{Data: 0}}},
		},
	}

	encoded, err := EncodeChunk(original)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeChunk(encoded)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !reflect.DeepEqual(original, decoded) {
		t.Fatalf("round-trip mismatch:\n original=%+v\n decoded =%+v", original, decoded)
	}
}

func TestDecodeChunkRejectsGarbage(t *testing.T) {
	if _, err := DecodeChunk([]byte{0x01}); err == nil {
		t.Fatal("expected error decoding a truncated/garbage buffer")
	}
}

func TestEmptyChunkRoundTrip(t *testing.T) {
	encoded, err := EncodeChunk(&Chunk{Size: 0})
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeChunk(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Size != 0 || len(decoded.Vectors) != 0 {
		t.Fatalf("unexpected empty-chunk decode: %+v", decoded)
	}
}
