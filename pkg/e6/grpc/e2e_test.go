package grpc

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/vector"
)

// e2eServer is a minimal real gRPC QueryEngineService used to prove the full
// stack: gRPC transport + protobuf + Thrift columnar codec + decoder.
type e2eServer struct {
	engine.UnimplementedQueryEngineServiceServer
	served bool
}

func (*e2eServer) Authenticate(context.Context, *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
	return &engine.AuthenticateResponse{SessionId: "s"}, nil
}
func (*e2eServer) PrepareStatementV2(context.Context, *engine.PrepareStatementV2Request) (*engine.PrepareStatementResponse, error) {
	return &engine.PrepareStatementResponse{EngineIP: "127.0.0.1", QueryId: "q", SessionId: "s"}, nil
}
func (*e2eServer) ExecuteStatementV2(context.Context, *engine.ExecuteStatementV2Request) (*engine.ExecuteStatementResponse, error) {
	return &engine.ExecuteStatementResponse{SessionId: "s"}, nil
}
func (*e2eServer) GetResultMetadata(context.Context, *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
	return &engine.GetResultMetadataResponse{ResultMetaData: e2eMeta()}, nil
}
func (s *e2eServer) GetNextResultBatch(context.Context, *engine.GetNextResultBatchRequest) (*engine.GetNextResultBatchResponse, error) {
	if s.served {
		return &engine.GetNextResultBatchResponse{}, nil
	}
	s.served = true
	chunk := &vector.Chunk{
		Size: 2,
		Vectors: []*vector.Vector{
			{Size: 2, VectorType: vector.VectorTypeLONG, Data: &vector.Data{Int64Data: &vector.Int64Data{Data: []int64{1, 2}}}},
			{Size: 2, VectorType: vector.VectorTypeSTRING, NullSet: []bool{false, true}, Data: &vector.Data{VarcharData: &vector.VarcharData{Data: []string{"alice", ""}}}},
		},
	}
	b, err := vector.EncodeChunk(chunk)
	if err != nil {
		return nil, err
	}
	return &engine.GetNextResultBatchResponse{ResultBatch: b}, nil
}
func (*e2eServer) ClearOrCancelQuery(context.Context, *engine.ClearOrCancelQueryRequest) (*engine.ClearOrCancelQueryResponse, error) {
	return &engine.ClearOrCancelQueryResponse{}, nil
}

func e2eMeta() []byte {
	var b []byte
	b = binary.BigEndian.AppendUint64(b, 2)
	b = binary.BigEndian.AppendUint32(b, 2)
	for _, f := range [][4]string{{"id", "LONG", "", ""}, {"name", "STRING", "", ""}} {
		for _, s := range f {
			b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
			b = append(b, []byte(s)...)
		}
	}
	return b
}

func TestEndToEndQueryThroughRealGRPC(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	srv := grpc.NewServer()
	engine.RegisterQueryEngineServiceServer(srv, &e2eServer{})
	go func() { _ = srv.Serve(lis) }()
	defer srv.Stop()

	port := lis.Addr().(*net.TCPAddr).Port
	client, err := Dial(Config{Host: "127.0.0.1", Port: port, TLSEnabled: false, Cluster: "c", MaxRows: 100})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := client.Execute(ctx, e6.ExecuteRequest{SQL: "select id, name from users"})
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	defer func() { _ = rows.Close() }()
	sch := rows.Schema()
	if len(sch.Columns) != 2 || sch.Columns[0].Name != "id" || sch.Columns[1].EngineType != "STRING" {
		t.Fatalf("unexpected schema: %+v", sch.Columns)
	}

	var got [][]any
	for rows.Next() {
		vals, err := rows.Scan()
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, vals)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iteration error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(got))
	}
	if got[0][0].(int64) != 1 || got[0][1].(string) != "alice" {
		t.Fatalf("row 0 = %v", got[0])
	}
	// row 1 name is NULL (nullSet[1]=true)
	if got[1][0].(int64) != 2 || got[1][1] != nil {
		t.Fatalf("row 1 = %v (expected [2, <nil>])", got[1])
	}
}
