package grpc

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc/metadata"

	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
)

func strategyOf(ctx context.Context) string {
	md, _ := metadata.FromOutgoingContext(ctx)
	if v := md.Get(headerStrategy); len(v) > 0 {
		return v[0]
	}
	return ""
}

func TestSessionAuthSuccess(t *testing.T) {
	f := &fakeEngine{}
	s := newSession(f, "cluster-uuid", "user@e6data.com", "tok")

	id, strat, err := s.ensure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id != "sess-1" || strat != StrategyBlue {
		t.Fatalf("unexpected id=%q strat=%q", id, strat)
	}
	if got := f.lastOutgoingMD.Get(headerClusterName); len(got) == 0 || got[0] != "cluster-uuid" {
		t.Fatalf("cluster-name header missing/wrong: %v", got)
	}
}

func TestSessionBlueGreenFailover(t *testing.T) {
	f := &fakeEngine{}
	f.authFn = func(ctx context.Context, in *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
		if strategyOf(ctx) == string(StrategyBlue) {
			return nil, errors.New("wrong strategy (456)")
		}
		return &engine.AuthenticateResponse{SessionId: "sess-green"}, nil
	}
	s := newSession(f, "c", "u", "t")

	id, strat, err := s.ensure(context.Background())
	if err != nil {
		t.Fatalf("expected failover to green, got err %v", err)
	}
	if id != "sess-green" || strat != StrategyGreen {
		t.Fatalf("expected green session, got id=%q strat=%q", id, strat)
	}
}

func TestSessionInvalidateReauths(t *testing.T) {
	calls := 0
	f := &fakeEngine{}
	f.authFn = func(ctx context.Context, in *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
		calls++
		return &engine.AuthenticateResponse{SessionId: "sess-1"}, nil
	}
	s := newSession(f, "c", "u", "t")

	if _, _, err := s.ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ensure(context.Background()); err != nil { // cached, no new auth
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("expected session reuse (1 auth), got %d", calls)
	}
	s.invalidate()
	if _, _, err := s.ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected re-auth after invalidate, got %d auths", calls)
	}
}

func TestSessionAuthFailureClassified(t *testing.T) {
	f := &fakeEngine{}
	f.authFn = func(ctx context.Context, in *engine.AuthenticateRequest) (*engine.AuthenticateResponse, error) {
		return nil, errors.New("access denied")
	}
	s := newSession(f, "c", "u", "t")
	if _, _, err := s.ensure(context.Background()); err == nil {
		t.Fatal("expected auth error")
	}
}
