// Package add is the addition operation.
package add

import "example.com/calc/internal/ops"

// Add adds two numbers.
type Add struct{}

var _ ops.Operation = Add{}

// Symbol returns "+".
func (Add) Symbol() string { return "+" }

// Apply returns a + b.
func (Add) Apply(a, b float64) (float64, error) { return a + b, nil }
