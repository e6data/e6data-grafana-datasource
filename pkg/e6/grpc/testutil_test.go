package grpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
)

// fakeEngine implements engine.QueryEngineServiceClient for tests. It embeds the
// generated client interface so the many RPCs we don't exercise are satisfied
// (they panic only if actually called); the methods below override the ones we
// use. Unset hooks return sensible zero responses.
type fakeEngine struct {
	engine.QueryEngineServiceClient
	authFn    func(ctx context.Context, in *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error)
	prepareFn func(ctx context.Context, in *engine.PrepareStatementV2Request) (*engine.PrepareStatementResponse, error)
	metaFn    func(ctx context.Context, in *engine.GetResultMetadataRequest) (*engine.GetResultMetadataResponse, error)
	batchFn   func(ctx context.Context, in *engine.GetNextResultBatchRequest) (*engine.GetNextResultBatchResponse, error)
	cancelFn  func(ctx context.Context, in *engine.CancelQueryRequest) (*engine.CancelQueryResponse, error)
	schemasFn func(ctx context.Context, in *engine.GetSchemaNamesV2Request) (*engine.GetSchemaNamesResponse, error)

	lastOutgoingMD metadata.MD
}

func capture(ctx context.Context, f *fakeEngine) {
	if md, ok := metadata.FromOutgoingContext(ctx); ok {
		f.lastOutgoingMD = md
	}
}

func (f *fakeEngine) Authenticate(ctx context.Context, in *engine.AuthenticateRequest, _ ...grpc.CallOption) (*engine.AuthenticateResponse, error) {
	capture(ctx, f)
	if f.authFn != nil {
		return f.authFn(ctx, in)
	}
	return &engine.AuthenticateResponse{SessionId: "sess-1"}, nil
}
func (f *fakeEngine) PrepareStatementV2(ctx context.Context, in *engine.PrepareStatementV2Request, _ ...grpc.CallOption) (*engine.PrepareStatementResponse, error) {
	capture(ctx, f)
	if f.prepareFn != nil {
		return f.prepareFn(ctx, in)
	}
	return &engine.PrepareStatementResponse{EngineIP: "10.0.0.9", QueryId: "q-1", SessionId: in.SessionId}, nil
}
func (f *fakeEngine) ExecuteStatementV2(ctx context.Context, in *engine.ExecuteStatementV2Request, _ ...grpc.CallOption) (*engine.ExecuteStatementResponse, error) {
	capture(ctx, f)
	return &engine.ExecuteStatementResponse{SessionId: in.SessionId}, nil
}
func (f *fakeEngine) GetResultMetadata(ctx context.Context, in *engine.GetResultMetadataRequest, _ ...grpc.CallOption) (*engine.GetResultMetadataResponse, error) {
	capture(ctx, f)
	if f.metaFn != nil {
		return f.metaFn(ctx, in)
	}
	return &engine.GetResultMetadataResponse{}, nil
}
func (f *fakeEngine) GetNextResultBatch(ctx context.Context, in *engine.GetNextResultBatchRequest, _ ...grpc.CallOption) (*engine.GetNextResultBatchResponse, error) {
	capture(ctx, f)
	if f.batchFn != nil {
		return f.batchFn(ctx, in)
	}
	return &engine.GetNextResultBatchResponse{}, nil // empty batch => EOF
}
func (f *fakeEngine) CancelQuery(ctx context.Context, in *engine.CancelQueryRequest, _ ...grpc.CallOption) (*engine.CancelQueryResponse, error) {
	capture(ctx, f)
	if f.cancelFn != nil {
		return f.cancelFn(ctx, in)
	}
	return &engine.CancelQueryResponse{}, nil
}
func (f *fakeEngine) ClearOrCancelQuery(ctx context.Context, in *engine.ClearOrCancelQueryRequest, _ ...grpc.CallOption) (*engine.ClearOrCancelQueryResponse, error) {
	capture(ctx, f)
	return &engine.ClearOrCancelQueryResponse{}, nil
}
func (f *fakeEngine) Status(ctx context.Context, in *engine.StatusRequest, _ ...grpc.CallOption) (*engine.StatusResponse, error) {
	capture(ctx, f)
	return &engine.StatusResponse{Status: true, RowCount: 7}, nil
}
func (f *fakeEngine) ExplainAnalyze(ctx context.Context, in *engine.ExplainAnalyzeRequest, _ ...grpc.CallOption) (*engine.ExplainAnalyzeResponse, error) {
	capture(ctx, f)
	return &engine.ExplainAnalyzeResponse{}, nil
}
func (f *fakeEngine) GetCataloges(ctx context.Context, in *engine.GetCatalogesRequest, _ ...grpc.CallOption) (*engine.GetCatalogesResponse, error) {
	capture(ctx, f)
	return &engine.GetCatalogesResponse{CatalogResponses: []*engine.CatalogResponse{{Name: "hive"}, {Name: "iceberg"}}}, nil
}
func (f *fakeEngine) GetSchemaNamesV2(ctx context.Context, in *engine.GetSchemaNamesV2Request, _ ...grpc.CallOption) (*engine.GetSchemaNamesResponse, error) {
	capture(ctx, f)
	if f.schemasFn != nil {
		return f.schemasFn(ctx, in)
	}
	return &engine.GetSchemaNamesResponse{Schemas: []string{"public", "sales"}}, nil
}
func (f *fakeEngine) GetTablesV2(ctx context.Context, in *engine.GetTablesV2Request, _ ...grpc.CallOption) (*engine.GetTablesResponse, error) {
	capture(ctx, f)
	return &engine.GetTablesResponse{Tables: []string{"orders", "customers"}}, nil
}
func (f *fakeEngine) GetColumnsV2(ctx context.Context, in *engine.GetColumnsV2Request, _ ...grpc.CallOption) (*engine.GetColumnsResponse, error) {
	capture(ctx, f)
	return &engine.GetColumnsResponse{FieldInfo: []*engine.GFieldInfo{{FieldName: "id", FieldType: "LONG"}}}, nil
}
func (f *fakeEngine) DryRunV2(ctx context.Context, in *engine.DryRunRequestV2, _ ...grpc.CallOption) (*engine.DryRunResponse, error) {
	capture(ctx, f)
	return &engine.DryRunResponse{DryrunValue: "ok"}, nil
}
func (f *fakeEngine) HealthCheck(ctx context.Context, in *engine.HealthCheckRequest, _ ...grpc.CallOption) (*engine.HealthCheckResponse, error) {
	capture(ctx, f)
	return &engine.HealthCheckResponse{}, nil
}
