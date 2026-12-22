// Package parse turns the text a user typed into an expr.Expr.
package parse

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"example.com/calc/internal/expr"
)

// ErrSyntax is returned for input that is not a valid expression.
var ErrSyntax = errors.New("syntax error")

// Parse parses "<number> <op> <number>", the only form the first loop needs.
func Parse(s string) (expr.Expr, error) {
	fields := strings.Fields(s)
	if len(fields) != 3 {
		return nil, fmt.Errorf("%w: want <number> <op> <number>", ErrSyntax)
	}
	left, err := number(fields[0])
	if err != nil {
		return nil, err
	}
	right, err := number(fields[2])
	if err != nil {
		return nil, err
	}
	return expr.Binary{Op: expr.Op(fields[1]), Left: left, Right: right}, nil
}

func number(s string) (expr.Number, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return expr.Number{}, fmt.Errorf("%w: %q is not a number", ErrSyntax, s)
	}
	return expr.Number{Value: v}, nil
}
