// Package vector mirrors proto/e6x_vector.thrift: the columnar result format the
// e6data engine returns inside GetNextResultBatchResponse.resultBatch (a Thrift
// TBinaryProtocol blob).
//
// The struct definitions match the Thrift IDL exactly. DecodeChunk/EncodeChunk
// implement the TBinaryProtocol wire codec by hand against the Apache Thrift Go
// runtime — this preserves the clean Go field names used by the (tested)
// columnar decoder in pkg/e6/grpc/decode.go, rather than adopting the renamed
// shapes the Thrift compiler would emit. Field IDs/types below are authoritative
// per proto/e6x_vector.thrift.
package vector

import (
	"context"

	"github.com/apache/thrift/lib/go/thrift"
)

// VectorType enumerates the engine's column types. Order matches the Thrift enum
// (proto/e6x_vector.thrift) so ordinal values are wire-stable.
type VectorType int32

const (
	VectorTypeBINARY VectorType = iota
	VectorTypeBOOLEAN
	VectorTypeDOUBLE
	VectorTypeFLOAT
	VectorTypeINT96
	VectorTypeINTEGER
	VectorTypeLONG
	VectorTypeSTRING
	VectorTypeDATE
	VectorTypeDATETIME
	VectorTypeTIMESTAMP
	VectorTypeSTRUCT
	VectorTypeMAP
	VectorTypeARRAY
	VectorTypeNULL
	VectorTypeTIMESTAMP_TZ
	VectorTypeDECIMAL128
)

func (v VectorType) String() string {
	switch v {
	case VectorTypeBINARY:
		return "BINARY"
	case VectorTypeBOOLEAN:
		return "BOOLEAN"
	case VectorTypeDOUBLE:
		return "DOUBLE"
	case VectorTypeFLOAT:
		return "FLOAT"
	case VectorTypeINT96:
		return "INT96"
	case VectorTypeINTEGER:
		return "INTEGER"
	case VectorTypeLONG:
		return "LONG"
	case VectorTypeSTRING:
		return "STRING"
	case VectorTypeDATE:
		return "DATE"
	case VectorTypeDATETIME:
		return "DATETIME"
	case VectorTypeTIMESTAMP:
		return "TIMESTAMP"
	case VectorTypeSTRUCT:
		return "STRUCT"
	case VectorTypeMAP:
		return "MAP"
	case VectorTypeARRAY:
		return "ARRAY"
	case VectorTypeNULL:
		return "NULL"
	case VectorTypeTIMESTAMP_TZ:
		return "TIMESTAMP_TZ"
	case VectorTypeDECIMAL128:
		return "DECIMAL128"
	default:
		return "UNKNOWN"
	}
}

// Data is the Thrift union of per-type column payloads. Exactly one pointer is
// non-nil for a given vector (mirrors a Thrift union).
type Data struct {
	BoolData       *BoolData
	Int32Data      *Int32Data
	Int64Data      *Int64Data
	DateData       *DateData
	Float32Data    *Float32Data
	Float64Data    *Float64Data
	VarcharData    *VarcharData
	TimeData       *TimeData
	Decimal128Data *Decimal128Data

	// Constant-vector variants (single value broadcast across `size` rows).
	BoolConstantData              *BoolConstantData
	DateConstantData              *DateConstantData
	NullConstantData              *NullConstantData
	NumericConstantData           *NumericConstantData
	NumericDecimalConstantData    *NumericDecimalConstantData
	NumericDecimal128ConstantData *NumericDecimal128ConstantData
	TemporalIntervalConstantData  *TemporalIntervalConstantData
	TimeConstantData              *TimeConstantData
	VarcharConstantData           *VarcharConstantData
}

type BoolData struct{ Data []bool }
type Int32Data struct{ Data []int32 }
type Int64Data struct{ Data []int64 }
type DateData struct{ Data []int64 } // epoch microseconds
type Float32Data struct{ Data []float64 }
type Float64Data struct{ Data []float64 }
type VarcharData struct{ Data []string }

// Decimal128Data carries unscaled 16-byte big-endian two's-complement values and
// a shared scale; the decoded number is unscaled / 10^Scale.
type Decimal128Data struct {
	Data  [][]byte
	Scale int32
}

// TimeData holds epoch-microsecond temporals; ZoneData (optional, per row) carries
// the timezone offset string for TIMESTAMP_TZ.
type TimeData struct {
	Data     []int64
	ZoneData []string
}

type BoolConstantData struct{ Data bool }
type DateConstantData struct{ Data int64 }
type NullConstantData struct{ Data int8 }
type NumericConstantData struct{ Data int64 }
type NumericDecimalConstantData struct{ Data float64 }
type NumericDecimal128ConstantData struct {
	Data  []byte
	Scale int32
}
type TemporalIntervalConstantData struct{ Data int8 }
type TimeConstantData struct {
	Data     int64
	ZoneData *string
}
type VarcharConstantData struct{ Data string }

// Vector is one column of a Chunk.
type Vector struct {
	Size             int32
	VectorType       VectorType
	NullSet          []bool // true => the row at this index is NULL
	Data             *Data
	IsConstantVector bool
	ZoneOffset       string
	Format           string
}

// Chunk is the columnar batch returned per getNextResultBatch call.
type Chunk struct {
	Size    int32
	Vectors []*Vector
}

// DecodeChunk deserializes a Thrift-binary result batch into a *Chunk.
func DecodeChunk(data []byte) (*Chunk, error) {
	t := thrift.NewTMemoryBuffer()
	if _, err := t.Write(data); err != nil {
		return nil, err
	}
	p := thrift.NewTBinaryProtocolConf(t, &thrift.TConfiguration{})
	return readChunk(context.Background(), p)
}

// EncodeChunk serializes a *Chunk to Thrift-binary (used by the mock engine and
// round-trip tests). It is the exact inverse of DecodeChunk.
func EncodeChunk(c *Chunk) ([]byte, error) {
	t := thrift.NewTMemoryBuffer()
	p := thrift.NewTBinaryProtocolConf(t, &thrift.TConfiguration{})
	ctx := context.Background()
	if err := writeChunk(ctx, p, c); err != nil {
		return nil, err
	}
	if err := p.Flush(ctx); err != nil {
		return nil, err
	}
	return t.Bytes(), nil
}

// --- Chunk ---

func writeChunk(ctx context.Context, p thrift.TProtocol, c *Chunk) error {
	if err := p.WriteStructBegin(ctx, "Chunk"); err != nil {
		return err
	}
	if err := writeI32Field(ctx, p, "size", 1, c.Size); err != nil {
		return err
	}
	if err := p.WriteFieldBegin(ctx, "vectors", thrift.LIST, 2); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.STRUCT, len(c.Vectors)); err != nil {
		return err
	}
	for _, v := range c.Vectors {
		if err := writeVector(ctx, p, v); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	if err := p.WriteFieldEnd(ctx); err != nil {
		return err
	}
	return writeStructStop(ctx, p)
}

func readChunk(ctx context.Context, p thrift.TProtocol) (*Chunk, error) {
	c := &Chunk{}
	if _, err := p.ReadStructBegin(ctx); err != nil {
		return nil, err
	}
	for {
		_, ft, id, err := p.ReadFieldBegin(ctx)
		if err != nil {
			return nil, err
		}
		if ft == thrift.STOP {
			break
		}
		switch id {
		case 1:
			c.Size, err = p.ReadI32(ctx)
		case 2:
			_, n, lerr := p.ReadListBegin(ctx)
			if lerr != nil {
				return nil, lerr
			}
			for i := 0; i < n; i++ {
				v, verr := readVector(ctx, p)
				if verr != nil {
					return nil, verr
				}
				c.Vectors = append(c.Vectors, v)
			}
			err = p.ReadListEnd(ctx)
		default:
			err = p.Skip(ctx, ft)
		}
		if err != nil {
			return nil, err
		}
		if err := p.ReadFieldEnd(ctx); err != nil {
			return nil, err
		}
	}
	return c, p.ReadStructEnd(ctx)
}

// --- Vector ---

func writeVector(ctx context.Context, p thrift.TProtocol, v *Vector) error {
	if err := p.WriteStructBegin(ctx, "Vector"); err != nil {
		return err
	}
	if err := writeI32Field(ctx, p, "size", 1, v.Size); err != nil {
		return err
	}
	if err := writeI32Field(ctx, p, "vectorType", 2, int32(v.VectorType)); err != nil {
		return err
	}
	if err := p.WriteFieldBegin(ctx, "nullSet", thrift.LIST, 3); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.BOOL, len(v.NullSet)); err != nil {
		return err
	}
	for _, b := range v.NullSet {
		if err := p.WriteBool(ctx, b); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	if err := p.WriteFieldEnd(ctx); err != nil {
		return err
	}
	if v.Data != nil {
		if err := p.WriteFieldBegin(ctx, "data", thrift.STRUCT, 4); err != nil {
			return err
		}
		if err := writeData(ctx, p, v.Data); err != nil {
			return err
		}
		if err := p.WriteFieldEnd(ctx); err != nil {
			return err
		}
	}
	if err := writeBoolField(ctx, p, "isConstantVector", 5, v.IsConstantVector); err != nil {
		return err
	}
	if err := writeStringField(ctx, p, "zoneOffset", 6, v.ZoneOffset); err != nil {
		return err
	}
	if err := writeStringField(ctx, p, "format", 7, v.Format); err != nil {
		return err
	}
	return writeStructStop(ctx, p)
}

func readVector(ctx context.Context, p thrift.TProtocol) (*Vector, error) {
	v := &Vector{}
	if _, err := p.ReadStructBegin(ctx); err != nil {
		return nil, err
	}
	for {
		_, ft, id, err := p.ReadFieldBegin(ctx)
		if err != nil {
			return nil, err
		}
		if ft == thrift.STOP {
			break
		}
		switch id {
		case 1:
			v.Size, err = p.ReadI32(ctx)
		case 2:
			var t int32
			t, err = p.ReadI32(ctx)
			v.VectorType = VectorType(t)
		case 3:
			v.NullSet, err = readBoolList(ctx, p)
		case 4:
			v.Data, err = readData(ctx, p)
		case 5:
			v.IsConstantVector, err = p.ReadBool(ctx)
		case 6:
			v.ZoneOffset, err = p.ReadString(ctx)
		case 7:
			v.Format, err = p.ReadString(ctx)
		default:
			err = p.Skip(ctx, ft)
		}
		if err != nil {
			return nil, err
		}
		if err := p.ReadFieldEnd(ctx); err != nil {
			return nil, err
		}
	}
	return v, p.ReadStructEnd(ctx)
}

// --- Data union ---

func writeData(ctx context.Context, p thrift.TProtocol, d *Data) error {
	if err := p.WriteStructBegin(ctx, "Data"); err != nil {
		return err
	}
	var err error
	switch {
	case d.BoolData != nil:
		err = writeStructField(ctx, p, 1, func() error { return writeBoolListStruct(ctx, p, d.BoolData.Data) })
	case d.Int32Data != nil:
		err = writeStructField(ctx, p, 2, func() error { return writeI32ListStruct(ctx, p, d.Int32Data.Data) })
	case d.Int64Data != nil:
		err = writeStructField(ctx, p, 3, func() error { return writeI64ListStruct(ctx, p, d.Int64Data.Data) })
	case d.DateData != nil:
		err = writeStructField(ctx, p, 4, func() error { return writeI64ListStruct(ctx, p, d.DateData.Data) })
	case d.Float32Data != nil:
		err = writeStructField(ctx, p, 5, func() error { return writeDoubleListStruct(ctx, p, d.Float32Data.Data) })
	case d.Float64Data != nil:
		err = writeStructField(ctx, p, 6, func() error { return writeDoubleListStruct(ctx, p, d.Float64Data.Data) })
	case d.VarcharData != nil:
		err = writeStructField(ctx, p, 7, func() error { return writeStringListStruct(ctx, p, d.VarcharData.Data) })
	case d.BoolConstantData != nil:
		err = writeStructField(ctx, p, 8, func() error { return writeBoolField(ctx, p, "data", 1, d.BoolConstantData.Data) })
	case d.DateConstantData != nil:
		err = writeStructField(ctx, p, 9, func() error { return writeI64Field(ctx, p, "data", 1, d.DateConstantData.Data) })
	case d.NullConstantData != nil:
		err = writeStructField(ctx, p, 10, func() error { return writeByteField(ctx, p, 1, d.NullConstantData.Data) })
	case d.NumericConstantData != nil:
		err = writeStructField(ctx, p, 11, func() error { return writeI64Field(ctx, p, "data", 1, d.NumericConstantData.Data) })
	case d.NumericDecimalConstantData != nil:
		err = writeStructField(ctx, p, 12, func() error { return writeDoubleField(ctx, p, 1, d.NumericDecimalConstantData.Data) })
	case d.TemporalIntervalConstantData != nil:
		err = writeStructField(ctx, p, 13, func() error { return writeByteField(ctx, p, 1, d.TemporalIntervalConstantData.Data) })
	case d.TimeConstantData != nil:
		err = writeStructField(ctx, p, 14, func() error { return writeTimeConstant(ctx, p, d.TimeConstantData) })
	case d.VarcharConstantData != nil:
		err = writeStructField(ctx, p, 15, func() error { return writeStringField(ctx, p, "data", 1, d.VarcharConstantData.Data) })
	case d.TimeData != nil:
		err = writeStructField(ctx, p, 16, func() error { return writeTimeData(ctx, p, d.TimeData) })
	case d.Decimal128Data != nil:
		err = writeStructField(ctx, p, 17, func() error { return writeDecimal128(ctx, p, d.Decimal128Data) })
	case d.NumericDecimal128ConstantData != nil:
		err = writeStructField(ctx, p, 18, func() error { return writeNumericDecimal128(ctx, p, d.NumericDecimal128ConstantData) })
	}
	if err != nil {
		return err
	}
	return writeStructStop(ctx, p)
}

func readData(ctx context.Context, p thrift.TProtocol) (*Data, error) {
	d := &Data{}
	if _, err := p.ReadStructBegin(ctx); err != nil {
		return nil, err
	}
	for {
		_, ft, id, err := p.ReadFieldBegin(ctx)
		if err != nil {
			return nil, err
		}
		if ft == thrift.STOP {
			break
		}
		switch id {
		case 1:
			var l []bool
			l, err = readSingleBoolList(ctx, p)
			d.BoolData = &BoolData{Data: l}
		case 2:
			var l []int32
			l, err = readSingleI32List(ctx, p)
			d.Int32Data = &Int32Data{Data: l}
		case 3:
			var l []int64
			l, err = readSingleI64List(ctx, p)
			d.Int64Data = &Int64Data{Data: l}
		case 4:
			var l []int64
			l, err = readSingleI64List(ctx, p)
			d.DateData = &DateData{Data: l}
		case 5:
			var l []float64
			l, err = readSingleDoubleList(ctx, p)
			d.Float32Data = &Float32Data{Data: l}
		case 6:
			var l []float64
			l, err = readSingleDoubleList(ctx, p)
			d.Float64Data = &Float64Data{Data: l}
		case 7:
			var l []string
			l, err = readSingleStringList(ctx, p)
			d.VarcharData = &VarcharData{Data: l}
		case 8:
			var b bool
			b, err = readSingleBool(ctx, p)
			d.BoolConstantData = &BoolConstantData{Data: b}
		case 9:
			var n int64
			n, err = readSingleI64(ctx, p)
			d.DateConstantData = &DateConstantData{Data: n}
		case 10:
			var b int8
			b, err = readSingleByte(ctx, p)
			d.NullConstantData = &NullConstantData{Data: b}
		case 11:
			var n int64
			n, err = readSingleI64(ctx, p)
			d.NumericConstantData = &NumericConstantData{Data: n}
		case 12:
			var f float64
			f, err = readSingleDouble(ctx, p)
			d.NumericDecimalConstantData = &NumericDecimalConstantData{Data: f}
		case 13:
			var b int8
			b, err = readSingleByte(ctx, p)
			d.TemporalIntervalConstantData = &TemporalIntervalConstantData{Data: b}
		case 14:
			d.TimeConstantData, err = readTimeConstant(ctx, p)
		case 15:
			var s string
			s, err = readSingleString(ctx, p)
			d.VarcharConstantData = &VarcharConstantData{Data: s}
		case 16:
			d.TimeData, err = readTimeData(ctx, p)
		case 17:
			d.Decimal128Data, err = readDecimal128(ctx, p)
		case 18:
			d.NumericDecimal128ConstantData, err = readNumericDecimal128(ctx, p)
		default:
			err = p.Skip(ctx, ft)
		}
		if err != nil {
			return nil, err
		}
		if err := p.ReadFieldEnd(ctx); err != nil {
			return nil, err
		}
	}
	return d, p.ReadStructEnd(ctx)
}

// --- write helpers ---

func writeStructStop(ctx context.Context, p thrift.TProtocol) error {
	if err := p.WriteFieldStop(ctx); err != nil {
		return err
	}
	return p.WriteStructEnd(ctx)
}

// writeStructField writes a STRUCT-typed union field: field header, nested
// struct begin, the inner fields, struct stop, field end.
func writeStructField(ctx context.Context, p thrift.TProtocol, id int16, inner func() error) error {
	if err := p.WriteFieldBegin(ctx, "", thrift.STRUCT, id); err != nil {
		return err
	}
	if err := p.WriteStructBegin(ctx, ""); err != nil {
		return err
	}
	if err := inner(); err != nil {
		return err
	}
	if err := writeStructStop(ctx, p); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeI32Field(ctx context.Context, p thrift.TProtocol, name string, id int16, v int32) error {
	if err := p.WriteFieldBegin(ctx, name, thrift.I32, id); err != nil {
		return err
	}
	if err := p.WriteI32(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeI64Field(ctx context.Context, p thrift.TProtocol, name string, id int16, v int64) error {
	if err := p.WriteFieldBegin(ctx, name, thrift.I64, id); err != nil {
		return err
	}
	if err := p.WriteI64(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeBoolField(ctx context.Context, p thrift.TProtocol, name string, id int16, v bool) error {
	if err := p.WriteFieldBegin(ctx, name, thrift.BOOL, id); err != nil {
		return err
	}
	if err := p.WriteBool(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeStringField(ctx context.Context, p thrift.TProtocol, name string, id int16, v string) error {
	if err := p.WriteFieldBegin(ctx, name, thrift.STRING, id); err != nil {
		return err
	}
	if err := p.WriteString(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeByteField(ctx context.Context, p thrift.TProtocol, id int16, v int8) error {
	if err := p.WriteFieldBegin(ctx, "", thrift.BYTE, id); err != nil {
		return err
	}
	if err := p.WriteByte(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeDoubleField(ctx context.Context, p thrift.TProtocol, id int16, v float64) error {
	if err := p.WriteFieldBegin(ctx, "", thrift.DOUBLE, id); err != nil {
		return err
	}
	if err := p.WriteDouble(ctx, v); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeI64ListStruct(ctx context.Context, p thrift.TProtocol, data []int64) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.I64, len(data)); err != nil {
		return err
	}
	for _, x := range data {
		if err := p.WriteI64(ctx, x); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeI32ListStruct(ctx context.Context, p thrift.TProtocol, data []int32) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.I32, len(data)); err != nil {
		return err
	}
	for _, x := range data {
		if err := p.WriteI32(ctx, x); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeBoolListStruct(ctx context.Context, p thrift.TProtocol, data []bool) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.BOOL, len(data)); err != nil {
		return err
	}
	for _, x := range data {
		if err := p.WriteBool(ctx, x); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeDoubleListStruct(ctx context.Context, p thrift.TProtocol, data []float64) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.DOUBLE, len(data)); err != nil {
		return err
	}
	for _, x := range data {
		if err := p.WriteDouble(ctx, x); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeStringListStruct(ctx context.Context, p thrift.TProtocol, data []string) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.STRING, len(data)); err != nil {
		return err
	}
	for _, x := range data {
		if err := p.WriteString(ctx, x); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	return p.WriteFieldEnd(ctx)
}

func writeDecimal128(ctx context.Context, p thrift.TProtocol, d *Decimal128Data) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.LIST, 1); err != nil {
		return err
	}
	if err := p.WriteListBegin(ctx, thrift.STRING, len(d.Data)); err != nil {
		return err
	}
	for _, b := range d.Data {
		if err := p.WriteBinary(ctx, b); err != nil {
			return err
		}
	}
	if err := p.WriteListEnd(ctx); err != nil {
		return err
	}
	if err := p.WriteFieldEnd(ctx); err != nil {
		return err
	}
	return writeI32Field(ctx, p, "scale", 2, d.Scale)
}

func writeNumericDecimal128(ctx context.Context, p thrift.TProtocol, d *NumericDecimal128ConstantData) error {
	if err := p.WriteFieldBegin(ctx, "data", thrift.STRING, 1); err != nil {
		return err
	}
	if err := p.WriteBinary(ctx, d.Data); err != nil {
		return err
	}
	if err := p.WriteFieldEnd(ctx); err != nil {
		return err
	}
	return writeI32Field(ctx, p, "scale", 2, d.Scale)
}

func writeTimeConstant(ctx context.Context, p thrift.TProtocol, d *TimeConstantData) error {
	if err := writeI64Field(ctx, p, "data", 1, d.Data); err != nil {
		return err
	}
	if d.ZoneData != nil {
		return writeStringField(ctx, p, "zoneData", 2, *d.ZoneData)
	}
	return nil
}

func writeTimeData(ctx context.Context, p thrift.TProtocol, d *TimeData) error {
	if err := writeI64ListStruct(ctx, p, d.Data); err != nil {
		return err
	}
	if d.ZoneData != nil {
		if err := p.WriteFieldBegin(ctx, "zoneData", thrift.LIST, 2); err != nil {
			return err
		}
		if err := p.WriteListBegin(ctx, thrift.STRING, len(d.ZoneData)); err != nil {
			return err
		}
		for _, z := range d.ZoneData {
			if err := p.WriteString(ctx, z); err != nil {
				return err
			}
		}
		if err := p.WriteListEnd(ctx); err != nil {
			return err
		}
		return p.WriteFieldEnd(ctx)
	}
	return nil
}

// --- read helpers ---

func readBoolList(ctx context.Context, p thrift.TProtocol) ([]bool, error) {
	_, n, err := p.ReadListBegin(ctx)
	if err != nil {
		return nil, err
	}
	var out []bool // nil for empty, so it round-trips against an unset NullSet
	for i := 0; i < n; i++ {
		v, e := p.ReadBool(ctx)
		if e != nil {
			return nil, e
		}
		out = append(out, v)
	}
	return out, p.ReadListEnd(ctx)
}

// readLeaf reads a single-field leaf struct, invoking fn for field id 1.
func readLeaf(ctx context.Context, p thrift.TProtocol, fn func(id int16, ft thrift.TType) error) error {
	if _, err := p.ReadStructBegin(ctx); err != nil {
		return err
	}
	for {
		_, ft, id, err := p.ReadFieldBegin(ctx)
		if err != nil {
			return err
		}
		if ft == thrift.STOP {
			break
		}
		if err := fn(id, ft); err != nil {
			return err
		}
		if err := p.ReadFieldEnd(ctx); err != nil {
			return err
		}
	}
	return p.ReadStructEnd(ctx)
}

func readSingleI64List(ctx context.Context, p thrift.TProtocol) ([]int64, error) {
	var out []int64
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		_, n, e := p.ReadListBegin(ctx)
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			v, ve := p.ReadI64(ctx)
			if ve != nil {
				return ve
			}
			out = append(out, v)
		}
		return p.ReadListEnd(ctx)
	})
	return out, err
}

func readSingleI32List(ctx context.Context, p thrift.TProtocol) ([]int32, error) {
	var out []int32
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		_, n, e := p.ReadListBegin(ctx)
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			v, ve := p.ReadI32(ctx)
			if ve != nil {
				return ve
			}
			out = append(out, v)
		}
		return p.ReadListEnd(ctx)
	})
	return out, err
}

func readSingleBoolList(ctx context.Context, p thrift.TProtocol) ([]bool, error) {
	var out []bool
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		l, e := readBoolList(ctx, p)
		out = l
		return e
	})
	return out, err
}

func readSingleDoubleList(ctx context.Context, p thrift.TProtocol) ([]float64, error) {
	var out []float64
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		_, n, e := p.ReadListBegin(ctx)
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			v, ve := p.ReadDouble(ctx)
			if ve != nil {
				return ve
			}
			out = append(out, v)
		}
		return p.ReadListEnd(ctx)
	})
	return out, err
}

func readSingleStringList(ctx context.Context, p thrift.TProtocol) ([]string, error) {
	var out []string
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		_, n, e := p.ReadListBegin(ctx)
		if e != nil {
			return e
		}
		for i := 0; i < n; i++ {
			v, ve := p.ReadString(ctx)
			if ve != nil {
				return ve
			}
			out = append(out, v)
		}
		return p.ReadListEnd(ctx)
	})
	return out, err
}

func readSingleBool(ctx context.Context, p thrift.TProtocol) (bool, error) {
	var out bool
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		v, e := p.ReadBool(ctx)
		out = v
		return e
	})
	return out, err
}

func readSingleI64(ctx context.Context, p thrift.TProtocol) (int64, error) {
	var out int64
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		v, e := p.ReadI64(ctx)
		out = v
		return e
	})
	return out, err
}

func readSingleByte(ctx context.Context, p thrift.TProtocol) (int8, error) {
	var out int8
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		v, e := p.ReadByte(ctx)
		out = v
		return e
	})
	return out, err
}

func readSingleDouble(ctx context.Context, p thrift.TProtocol) (float64, error) {
	var out float64
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		v, e := p.ReadDouble(ctx)
		out = v
		return e
	})
	return out, err
}

func readSingleString(ctx context.Context, p thrift.TProtocol) (string, error) {
	var out string
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		if id != 1 {
			return p.Skip(ctx, ft)
		}
		v, e := p.ReadString(ctx)
		out = v
		return e
	})
	return out, err
}

func readDecimal128(ctx context.Context, p thrift.TProtocol) (*Decimal128Data, error) {
	d := &Decimal128Data{}
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		switch id {
		case 1:
			_, n, e := p.ReadListBegin(ctx)
			if e != nil {
				return e
			}
			for i := 0; i < n; i++ {
				b, be := p.ReadBinary(ctx)
				if be != nil {
					return be
				}
				d.Data = append(d.Data, b)
			}
			return p.ReadListEnd(ctx)
		case 2:
			v, e := p.ReadI32(ctx)
			d.Scale = v
			return e
		default:
			return p.Skip(ctx, ft)
		}
	})
	return d, err
}

func readNumericDecimal128(ctx context.Context, p thrift.TProtocol) (*NumericDecimal128ConstantData, error) {
	d := &NumericDecimal128ConstantData{}
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		switch id {
		case 1:
			b, e := p.ReadBinary(ctx)
			d.Data = b
			return e
		case 2:
			v, e := p.ReadI32(ctx)
			d.Scale = v
			return e
		default:
			return p.Skip(ctx, ft)
		}
	})
	return d, err
}

func readTimeConstant(ctx context.Context, p thrift.TProtocol) (*TimeConstantData, error) {
	d := &TimeConstantData{}
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		switch id {
		case 1:
			v, e := p.ReadI64(ctx)
			d.Data = v
			return e
		case 2:
			v, e := p.ReadString(ctx)
			if e != nil {
				return e
			}
			d.ZoneData = &v
			return nil
		default:
			return p.Skip(ctx, ft)
		}
	})
	return d, err
}

func readTimeData(ctx context.Context, p thrift.TProtocol) (*TimeData, error) {
	d := &TimeData{}
	err := readLeaf(ctx, p, func(id int16, ft thrift.TType) error {
		switch id {
		case 1:
			_, n, e := p.ReadListBegin(ctx)
			if e != nil {
				return e
			}
			for i := 0; i < n; i++ {
				v, ve := p.ReadI64(ctx)
				if ve != nil {
					return ve
				}
				d.Data = append(d.Data, v)
			}
			return p.ReadListEnd(ctx)
		case 2:
			_, n, e := p.ReadListBegin(ctx)
			if e != nil {
				return e
			}
			for i := 0; i < n; i++ {
				v, ve := p.ReadString(ctx)
				if ve != nil {
					return ve
				}
				d.ZoneData = append(d.ZoneData, v)
			}
			return p.ReadListEnd(ctx)
		default:
			return p.Skip(ctx, ft)
		}
	})
	return d, err
}
