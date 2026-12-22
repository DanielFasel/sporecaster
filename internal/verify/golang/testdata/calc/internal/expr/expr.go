// Package expr is the parsed form of an expression, shared by parse and eval.
package expr

import "strconv"

// Expr is a parsed expression.
type Expr interface {
	String() string
}

// Op is an operator symbol such as "+".
type Op string

// Number is a numeric literal.
type Number struct {
	Value float64
}

// Binary applies the operation Op to Left and Right.
type Binary struct {
	Op          Op
	Left, Right Expr
}

func (n Number) String() string { return strconv.FormatFloat(n.Value, 'g', -1, 64) }

func (b Binary) String() string {
	return "(" + b.Left.String() + " " + string(b.Op) + " " + b.Right.String() + ")"
}
