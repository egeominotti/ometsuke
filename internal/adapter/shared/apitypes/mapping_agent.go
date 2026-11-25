package apitypes

import "github.com/egeominotti/ometsuke/internal/domain/health"

// FromConnection maps where the connection to the agent stands. Since is
// left out when it is unknown, and Problem when there is none.
func FromConnection(c health.Connection) Agent {
	a := Agent{State: AgentState(c.State), Socket: c.Socket, Filter: c.Filter}
	if !c.Since.IsZero() {
		since := c.Since.UTC()
		a.Since = &since
	}
	if c.Problem != "" {
		problem := c.Problem
		a.Problem = &problem
	}
	return a
}
