package grpc

import (
	"context"

	"google.golang.org/grpc/metadata"
)

// Strategy is the e6data blue/green routing selector. A planner accepts requests
// for exactly one strategy; the wrong one is rejected (HTTP 456 in the reference
// client), prompting a switch to the other side.
type Strategy string

const (
	StrategyBlue  Strategy = "blue"
	StrategyGreen Strategy = "green"

	headerClusterName = "cluster-name"
	headerPlannerIP   = "plannerip"
	headerStrategy    = "strategy"
)

// other returns the opposite strategy, used when the engine rejects the current
// one during the blue/green probe.
func (s Strategy) other() Strategy {
	if s == StrategyBlue {
		return StrategyGreen
	}
	return StrategyBlue
}

// outgoingContext attaches the routing metadata e6data requires:
//   - cluster-name: the configured cluster UUID/name
//   - plannerip:    the engine IP returned by prepareStatement (sticky routing)
//   - strategy:     the current blue/green selection
//
// plannerip is omitted when empty (e.g. on the initial authenticate call).
func outgoingContext(ctx context.Context, cluster, plannerIP string, strat Strategy) context.Context {
	pairs := []string{headerClusterName, cluster, headerStrategy, string(strat)}
	if plannerIP != "" {
		pairs = append(pairs, headerPlannerIP, plannerIP)
	}
	return metadata.AppendToOutgoingContext(ctx, pairs...)
}
