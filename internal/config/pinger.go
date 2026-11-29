package config

import "context"

// Status is the result of a dependency health check.
type Status struct {
	Healthy bool
	Err     error
}

// Pinger reports whether a dependency is reachable.
type Pinger interface {
	Ping(ctx context.Context) Status
}
