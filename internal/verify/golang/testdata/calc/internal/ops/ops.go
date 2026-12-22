// Package ops holds the operations eval can apply, behind one interface, so
// a new operation is a new package and never a change to eval.
package ops

import (
	"errors"
	"fmt"
)

// Operation is one arithmetic operation.
type Operation interface {
	Symbol() string
	Apply(a, b float64) (float64, error)
}

// ErrUnknown is returned for a symbol no operation was registered under.
var ErrUnknown = errors.New("unknown operation")

var registry = map[string]Operation{}

// Register makes op available under its symbol.
func Register(op Operation) {
	registry[op.Symbol()] = op
}

// Lookup returns the operation registered under symbol.
func Lookup(symbol string) (Operation, error) {
	op, ok := registry[symbol]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknown, symbol)
	}
	return op, nil
}
