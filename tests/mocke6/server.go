// Command mocke6 is an in-repo mock of the e6data QueryEngineService. It lets CI
// and Grafana reviewers exercise the plugin end-to-end without a live e6data
// cluster (addressing the "technology available for testing" catalog gate).
//
//	go run ./tests/mocke6 -addr :50051
//
// It serves canned schemas/tables and a small result set so dashboards, health
// checks, variables, and cancellation all work against deterministic data.
package main

import (
	"context"
	"encoding/binary"
	"flag"
	"log"
	"net"
	"sync"
	"sync/atomic"

	"google.golang.org/grpc"

	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/vector"
)

type server struct {
	engine.UnimplementedQueryEngineServiceServer
	queryCounter atomic.Int64
	served       sync.Map // queryId -> bool (batch already delivered)
}

func (s *server) Authenticate(context.Context, *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
	return &engine.AuthenticateResponse{SessionId: "mock-session"}, nil
}

func (s *server) PrepareStatementV2(context.Context, *engine.PrepareStatementV2Request) (*engine.PrepareStatementResponse, error) {
	id := s.queryCounter.Add(1)
	return &engine.PrepareStatementResponse{
		EngineIP:  "127.0.0.1",
		QueryId:   "mock-query-" + itoa(id),
		SessionId: "mock-session",
	}, nil
}

func (s *server) ExecuteStatementV2(context.Context, *engine.ExecuteStatementV2Request) (*engine.ExecuteStatementResponse, error) {
	return &engine.ExecuteStatementResponse{SessionId: "mock-session"}, nil
}

func (s *server) GetResultMetadata(context.Context, *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error) {
	return &engine.GetResultMetadataResponse{ResultMetaData: metaBlob(2, [][4]string{
		{"id", "LONG", "", ""},
		{"name", "STRING", "", ""},
	})}, nil
}

func (s *server) GetNextResultBatch(_ context.Context, in *engine.GetNextResultBatchRequest) (*engine.GetNextResultBatchResponse, error) {
	if _, done := s.served.LoadOrStore(in.GetQueryId(), true); done {
		return &engine.GetNextResultBatchResponse{}, nil // empty => EOF
	}
	chunk := &vector.Chunk{
		Size: 2,
		Vectors: []*vector.Vector{
			{Size: 2, VectorType: vector.VectorTypeLONG, Data: &vector.Data{Int64Data: &vector.Int64Data{Data: []int64{1, 2}}}},
			{Size: 2, VectorType: vector.VectorTypeSTRING, Data: &vector.Data{VarcharData: &vector.VarcharData{Data: []string{"alice", "bob"}}}},
		},
	}
	batch, err := vector.EncodeChunk(chunk)
	if err != nil {
		return nil, err
	}
	return &engine.GetNextResultBatchResponse{ResultBatch: batch}, nil
}

func (s *server) HealthCheck(context.Context, *engine.HealthCheckRequest) (*engine.HealthCheckResponse, error) {
	return &engine.HealthCheckResponse{}, nil
}
func (s *server) CancelQuery(context.Context, *engine.CancelQueryRequest) (*engine.CancelQueryResponse, error) {
	return &engine.CancelQueryResponse{}, nil
}
func (s *server) ClearOrCancelQuery(context.Context, *engine.ClearOrCancelQueryRequest) (*engine.ClearOrCancelQueryResponse, error) {
	return &engine.ClearOrCancelQueryResponse{}, nil
}
func (s *server) GetCataloges(context.Context, *engine.GetCatalogesRequest) (*engine.GetCatalogesResponse, error) {
	return &engine.GetCatalogesResponse{CatalogResponses: []*engine.CatalogResponse{{Name: "demo"}}}, nil
}
func (s *server) GetSchemaNamesV2(context.Context, *engine.GetSchemaNamesV2Request) (*engine.GetSchemaNamesResponse, error) {
	return &engine.GetSchemaNamesResponse{Schemas: []string{"public"}}, nil
}
func (s *server) GetTablesV2(context.Context, *engine.GetTablesV2Request) (*engine.GetTablesResponse, error) {
	return &engine.GetTablesResponse{Tables: []string{"users"}}, nil
}
func (s *server) GetColumnsV2(context.Context, *engine.GetColumnsV2Request) (*engine.GetColumnsResponse, error) {
	return &engine.GetColumnsResponse{FieldInfo: []*engine.GFieldInfo{
		{FieldName: "id", FieldType: "LONG"},
		{FieldName: "name", FieldType: "STRING"},
	}}, nil
}
func (s *server) DryRunV2(context.Context, *engine.DryRunRequestV2) (*engine.DryRunResponse, error) {
	return &engine.DryRunResponse{DryrunValue: "ok"}, nil
}

// metaBlob mirrors the engine's Java DataOutputStream result-metadata layout.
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

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func main() {
	addr := flag.String("addr", ":50051", "listen address")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	s := grpc.NewServer()
	engine.RegisterQueryEngineServiceServer(s, &server{})
	log.Printf("mock e6data engine listening on %s", *addr)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
