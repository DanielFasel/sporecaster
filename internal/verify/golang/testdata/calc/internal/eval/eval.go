// Package eval computes the value of a parsed expression.
package eval

import (
	"errors"
	"fmt"

	"example.com/calc/internal/expr"
	"example.com/calc/internal/ops"
)

// MaxDepth bounds how deeply an expression may nest.
const MaxDepth int = 32

// ErrTooDeep is returned for an expression nested deeper than MaxDepth.
var ErrTooDeep = errors.New("expression too deep")

// Eval returns the value of e.
func Eval(e expr.Expr) (float64, error) {
	return eval(e, 0)
}

func eval(e expr.Expr, depth int) (float64, error) {
	if depth > MaxDepth {
		return 0, ErrTooDeep
	}
	switch e := e.(type) {
	case expr.Number:
		return e.Value, nil
	case expr.Binary:
		op, err := ops.Lookup(string(e.Op))
		if err != nil {
			return 0, err
		}
		l, err := eval(e.Left, depth+1)
		if err != nil {
			return 0, err
		}
		r, err := eval(e.Right, depth+1)
		if err != nil {
			return 0, err
		}
		return op.Apply(l, r)
	}
	return 0, fmt.Errorf("cannot evaluate %T", e)
}
