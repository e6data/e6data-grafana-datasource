package grpc

import (
	"context"
	"sync"

	"github.com/e6data/e6data-grafana-datasource/pkg/e6"
	"github.com/e6data/e6data-grafana-datasource/pkg/protocol/engine"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
)

// session owns the authenticated e6data session id and the current blue/green
// strategy. It is safe for concurrent use; the session id is created lazily and
// reused across RPCs, matching the reference connector.
type session struct {
	eng      engine.QueryEngineServiceClient
	cluster  string
	username string
	token    string

	mu       sync.Mutex
	id       string
	strategy Strategy
	engineIP string // planner IP returned at auth, if any
}

func newSession(eng engine.QueryEngineServiceClient, cluster, username, token string) *session {
	return &session{eng: eng, cluster: cluster, username: username, token: token, strategy: StrategyBlue}
}

// ensure returns a valid session id, authenticating if necessary.
func (s *session) ensure(ctx context.Context) (string, Strategy, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.id != "" {
		return s.id, s.strategy, nil
	}
	id, strat, err := s.authLocked(ctx)
	return id, strat, err
}

// invalidate clears the cached session so the next ensure re-authenticates.
func (s *session) invalidate() {
	s.mu.Lock()
	s.id = ""
	s.mu.Unlock()
}

// authLocked authenticates, probing the opposite blue/green strategy if the
// engine rejects the current one. Caller must hold s.mu.
func (s *session) authLocked(ctx context.Context) (string, Strategy, error) {
	strat := s.strategy
	resp, err := s.tryAuth(ctx, strat)
	if err != nil {
		// Probe the other blue/green side. The reference client switches on an
		// HTTP 456, but some deployments reject the wrong strategy with a generic
		// error, so we always try the alternate before giving up.
		alt := strat.other()
		if resp2, err2 := s.tryAuth(ctx, alt); err2 == nil {
			resp, err, strat = resp2, nil, alt
		}
	}
	if err != nil {
		log.DefaultLogger.Warn("e6 authenticate failed", "cluster", s.cluster, "user", s.username, "strategy", strat, "err", err)
		return "", strat, e6.Classify(err)
	}
	s.id = resp.SessionId
	s.strategy = strat
	if resp.NewStrategy != nil && *resp.NewStrategy != "" {
		s.strategy = Strategy(*resp.NewStrategy)
	}
	if resp.EngineIP != nil {
		s.engineIP = *resp.EngineIP
	}
	log.DefaultLogger.Info("e6 authenticate ok",
		"cluster", s.cluster, "user", s.username,
		"strategy", s.strategy,
		"sessionIdLen", len(s.id),
		"engineIP", s.engineIP,
		"newStrategy", derefString(resp.NewStrategy))
	if s.id == "" {
		return "", s.strategy, e6.Classify(errEmptySession)
	}
	return s.id, s.strategy, nil
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *session) tryAuth(ctx context.Context, strat Strategy) (*engine.AuthenticateResponse, error) {
	mdCtx := outgoingContext(ctx, s.cluster, "", strat)
	return s.eng.Authenticate(mdCtx, &engine.AuthenticateRequest{User: s.username, Password: s.token})
}
