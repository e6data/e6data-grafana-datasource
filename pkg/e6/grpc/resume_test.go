package grpc

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/cluster"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
)

// fakeCluster implements cluster.ClusterServiceClient for resume tests.
type fakeCluster struct {
	resumeErr  error
	statusVal  string
	resumeHits int
}

func (f *fakeCluster) Resume(context.Context, *cluster.ResumeRequest, ...grpc.CallOption) (*cluster.ResumeResponse, error) {
	f.resumeHits++
	if f.resumeErr != nil {
		return nil, f.resumeErr
	}
	return &cluster.ResumeResponse{Status: "resuming"}, nil
}
func (f *fakeCluster) Suspend(context.Context, *cluster.SuspendRequest, ...grpc.CallOption) (*cluster.SuspendResponse, error) {
	return &cluster.SuspendResponse{}, nil
}
func (f *fakeCluster) Status(context.Context, *cluster.ClusterStatusRequest, ...grpc.CallOption) (*cluster.ClusterStatusResponse, error) {
	return &cluster.ClusterStatusResponse{Status: f.statusVal}, nil
}

func TestIsSuspended(t *testing.T) {
	if !isSuspended(status.Error(codes.Unavailable, "status: 503, cluster is suspended")) {
		t.Fatal("should detect suspended")
	}
	if isSuspended(status.Error(codes.Internal, "syntax error")) {
		t.Fatal("non-suspend error misclassified")
	}
	if isSuspended(nil) {
		t.Fatal("nil is not suspended")
	}
}

func TestStatusReady(t *testing.T) {
	ready := []string{"active", "ACTIVE", "running"}
	notReady := []string{"", "suspended", "resuming", "pending", "starting", "stopped", "initializing"}
	for _, s := range ready {
		if !statusReady(s) {
			t.Fatalf("%q should be ready", s)
		}
	}
	for _, s := range notReady {
		if statusReady(s) {
			t.Fatalf("%q should NOT be ready", s)
		}
	}
}

func TestResumeNoClusterClient(t *testing.T) {
	c := newClientWithStub(Config{Cluster: "c"}, &fakeEngine{})
	if err := c.resume(context.Background()); err == nil {
		t.Fatal("expected error when no cluster client is configured")
	}
}

func TestResumeSucceeds(t *testing.T) {
	c := newClientWithStub(Config{Cluster: "c"}, &fakeEngine{})
	fc := &fakeCluster{statusVal: "active"}
	c.cluster = fc
	if err := c.resume(context.Background()); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if fc.resumeHits == 0 {
		t.Fatal("expected Resume to be called")
	}
}

func TestResumeRPCError(t *testing.T) {
	c := newClientWithStub(Config{Cluster: "c"}, &fakeEngine{})
	c.cluster = &fakeCluster{resumeErr: status.Error(codes.Internal, "boom"), statusVal: "active"}
	if err := c.resume(context.Background()); err == nil {
		t.Fatal("expected resume to surface the RPC error")
	}
}

func TestAutoResumeOnSuspendedAuth(t *testing.T) {
	f := &fakeEngine{}
	calls := 0
	f.authFn = func(context.Context, *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
		calls++
		if calls <= 2 { // first ensure tries blue+green, both suspended
			return nil, status.Error(codes.Unavailable, "status: 503, cluster is suspended")
		}
		return &engine.AuthenticateResponse{SessionId: "sess-after-resume"}, nil
	}
	c := newClientWithStub(Config{Cluster: "c"}, f)
	c.cluster = &fakeCluster{statusVal: "active"}

	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping should succeed after auto-resume: %v", err)
	}
	if calls < 3 {
		t.Fatalf("expected re-auth after resume, got %d auth calls", calls)
	}
}
