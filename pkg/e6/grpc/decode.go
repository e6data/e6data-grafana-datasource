package grpc

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/vector"
)

// parseResultMetadata decodes the GetResultMetadataResponse.resultMetaData blob.
//
// The engine writes it with a Java DataOutputStream (big-endian):
//
//	long  rowCount
//	int   fieldCount
//	repeated fieldCount times:
//	  utf  name
//	  utf  type
//	  utf  zone
//	  utf  dateFormat
//
// where `utf` is Java's writeUTF: a 2-byte unsigned length followed by that many
// modified-UTF-8 bytes (ASCII identifiers decode trivially).
func parseResultMetadata(b []byte) (*e6.ResultSchema, error) {
	r := &disReader{buf: b}
	rowCount, err := r.readLong()
	if err != nil {
		return nil, fmt.Errorf("metadata: row count: %w", err)
	}
	fieldCount, err := r.readInt()
	if err != nil {
		return nil, fmt.Errorf("metadata: field count: %w", err)
	}
	if fieldCount < 0 || fieldCount > 1_000_000 {
		return nil, fmt.Errorf("metadata: implausible field count %d", fieldCount)
	}
	schema := &e6.ResultSchema{RowCount: rowCount, Columns: make([]e6.ResultColumn, 0, fieldCount)}
	for i := int32(0); i < fieldCount; i++ {
		name, err := r.readUTF()
		if err != nil {
			return nil, fmt.Errorf("metadata: field %d name: %w", i, err)
		}
		typ, err := r.readUTF()
		if err != nil {
			return nil, fmt.Errorf("metadata: field %d type: %w", i, err)
		}
		zone, err := r.readUTF()
		if err != nil {
			return nil, fmt.Errorf("metadata: field %d zone: %w", i, err)
		}
		format, err := r.readUTF()
		if err != nil {
			return nil, fmt.Errorf("metadata: field %d format: %w", i, err)
		}
		schema.Columns = append(schema.Columns, e6.ResultColumn{
			Name: name, EngineType: typ, Zone: zone, Format: format,
		})
	}
	return schema, nil
}

// disReader reads big-endian Java DataInputStream primitives with bounds checks.
type disReader struct {
	buf []byte
	pos int
}

func (r *disReader) need(n int) error {
	if r.pos+n > len(r.buf) {
		return fmt.Errorf("unexpected end of metadata (need %d at %d of %d)", n, r.pos, len(r.buf))
	}
	return nil
}

func (r *disReader) readLong() (int64, error) {
	if err := r.need(8); err != nil {
		return 0, err
	}
	v := binary.BigEndian.Uint64(r.buf[r.pos:])
	r.pos += 8
	return int64(v), nil
}

func (r *disReader) readInt() (int32, error) {
	if err := r.need(4); err != nil {
		return 0, err
	}
	v := binary.BigEndian.Uint32(r.buf[r.pos:])
	r.pos += 4
	return int32(v), nil
}

func (r *disReader) readUTF() (string, error) {
	if err := r.need(2); err != nil {
		return "", err
	}
	n := int(binary.BigEndian.Uint16(r.buf[r.pos:]))
	r.pos += 2
	if err := r.need(n); err != nil {
		return "", err
	}
	s := string(r.buf[r.pos : r.pos+n])
	r.pos += n
	return s, nil
}

// rowCount returns the number of rows in a chunk (max column length).
func rowCount(c *vector.Chunk) int {
	if c == nil {
		return 0
	}
	n := int(c.Size)
	for _, v := range c.Vectors {
		if l := vectorLen(v); l > n {
			n = l
		}
	}
	return n
}

func vectorLen(v *vector.Vector) int {
	if v == nil || v.Data == nil {
		return 0
	}
	if v.IsConstantVector {
		return int(v.Size)
	}
	d := v.Data
	switch {
	case d.BoolData != nil:
		return len(d.BoolData.Data)
	case d.Int32Data != nil:
		return len(d.Int32Data.Data)
	case d.Int64Data != nil:
		return len(d.Int64Data.Data)
	case d.DateData != nil:
		return len(d.DateData.Data)
	case d.Float32Data != nil:
		return len(d.Float32Data.Data)
	case d.Float64Data != nil:
		return len(d.Float64Data.Data)
	case d.VarcharData != nil:
		return len(d.VarcharData.Data)
	case d.TimeData != nil:
		return len(d.TimeData.Data)
	case d.Decimal128Data != nil:
		return len(d.Decimal128Data.Data)
	default:
		return int(v.Size)
	}
}

// vectorValue extracts the value of column `v` at row index `row`, returning nil
// for NULL. engineType disambiguates int64 columns that carry epoch-micros
// temporals from plain longs.
func vectorValue(v *vector.Vector, engineType string, row int) (any, error) {
	if v == nil || v.Data == nil {
		return nil, nil
	}
	if v.IsConstantVector {
		return constantValue(v, engineType)
	}
	if row < len(v.NullSet) && v.NullSet[row] {
		return nil, nil
	}
	d := v.Data
	switch {
	case d.BoolData != nil:
		return at(d.BoolData.Data, row)
	case d.Int32Data != nil:
		return at(d.Int32Data.Data, row)
	case d.Int64Data != nil:
		val, err := at(d.Int64Data.Data, row)
		if err != nil || val == nil {
			return val, err
		}
		if isTemporal(engineType) {
			return microsToTime(val.(int64), v.ZoneOffset), nil
		}
		return val, nil
	case d.DateData != nil:
		val, err := at(d.DateData.Data, row)
		if err != nil || val == nil {
			return val, err
		}
		return microsToTime(val.(int64), v.ZoneOffset), nil
	case d.TimeData != nil:
		val, err := at(d.TimeData.Data, row)
		if err != nil || val == nil {
			return val, err
		}
		zone := v.ZoneOffset
		if d.TimeData.ZoneData != nil && row < len(d.TimeData.ZoneData) {
			zone = d.TimeData.ZoneData[row]
		}
		return microsToTime(val.(int64), zone), nil
	case d.Float32Data != nil:
		return at(d.Float32Data.Data, row)
	case d.Float64Data != nil:
		return at(d.Float64Data.Data, row)
	case d.VarcharData != nil:
		return at(d.VarcharData.Data, row)
	case d.Decimal128Data != nil:
		if row >= len(d.Decimal128Data.Data) {
			return nil, fmt.Errorf("decimal128 row %d out of range", row)
		}
		return decimal128ToFloat(d.Decimal128Data.Data[row], d.Decimal128Data.Scale), nil
	default:
		return nil, nil
	}
}

// constantValue returns the single broadcast value of a constant vector.
func constantValue(v *vector.Vector, engineType string) (any, error) {
	d := v.Data
	switch {
	case d.NullConstantData != nil:
		return nil, nil
	case d.BoolConstantData != nil:
		return d.BoolConstantData.Data, nil
	case d.NumericConstantData != nil:
		if isTemporal(engineType) {
			return microsToTime(d.NumericConstantData.Data, v.ZoneOffset), nil
		}
		return d.NumericConstantData.Data, nil
	case d.NumericDecimalConstantData != nil:
		return d.NumericDecimalConstantData.Data, nil
	case d.NumericDecimal128ConstantData != nil:
		return decimal128ToFloat(d.NumericDecimal128ConstantData.Data, d.NumericDecimal128ConstantData.Scale), nil
	case d.DateConstantData != nil:
		return microsToTime(d.DateConstantData.Data, v.ZoneOffset), nil
	case d.TimeConstantData != nil:
		zone := v.ZoneOffset
		if d.TimeConstantData.ZoneData != nil {
			zone = *d.TimeConstantData.ZoneData
		}
		return microsToTime(d.TimeConstantData.Data, zone), nil
	case d.VarcharConstantData != nil:
		return d.VarcharConstantData.Data, nil
	default:
		return nil, nil
	}
}

// at safely indexes a typed slice, returning nil when out of range.
func at[T any](s []T, i int) (any, error) {
	if i < 0 || i >= len(s) {
		return nil, nil
	}
	return s[i], nil
}

// decimal128ToFloat converts a 16-byte big-endian two's-complement unscaled
// value plus scale into a float64 (unscaled / 10^scale). Precision beyond
// float64 is lost; see fieldType for the rationale.
func decimal128ToFloat(b []byte, scale int32) float64 {
	if len(b) == 0 {
		return 0
	}
	n := new(big.Int).SetBytes(b)
	if b[0]&0x80 != 0 { // negative: subtract 2^(bitlen)
		max := new(big.Int).Lsh(big.NewInt(1), uint(len(b)*8))
		n.Sub(n, max)
	}
	f := new(big.Float).SetPrec(128).SetInt(n)
	if scale > 0 {
		pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
		f.Quo(f, new(big.Float).SetPrec(128).SetInt(pow))
	}
	out, _ := f.Float64()
	return out
}

// microsToTime converts epoch microseconds to a time.Time, applying a timezone
// offset string (e.g. "+05:30") when present; otherwise UTC.
func microsToTime(micros int64, zone string) time.Time {
	t := time.UnixMicro(micros).UTC()
	if loc := parseZoneOffset(zone); loc != nil {
		t = t.In(loc)
	}
	return t
}

// parseZoneOffset parses "+HH:MM" / "-HH:MM" / "Z" / "UTC" into a *time.Location,
// returning nil for empty or unrecognized input (caller keeps UTC).
func parseZoneOffset(zone string) *time.Location {
	zone = strings.TrimSpace(zone)
	if zone == "" || strings.EqualFold(zone, "UTC") || zone == "Z" {
		return nil
	}
	sign := 1
	switch zone[0] {
	case '+':
		zone = zone[1:]
	case '-':
		sign = -1
		zone = zone[1:]
	default:
		return nil
	}
	parts := strings.SplitN(zone, ":", 2)
	hh, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil
	}
	mm := 0
	if len(parts) == 2 {
		if mm, err = strconv.Atoi(parts[1]); err != nil {
			return nil
		}
	}
	offset := sign * (hh*3600 + mm*60)
	return time.FixedZone(zone, offset)
}
