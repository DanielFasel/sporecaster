// Command calc evaluates arithmetic expressions.
package main

import (
	"fmt"
	"net/http"
	"os"

	"example.com/calc/internal/eval"
	"example.com/calc/internal/history"
	"example.com/calc/internal/ops"
	"example.com/calc/internal/ops/add"
	"example.com/calc/internal/parse"
	"example.com/calc/web"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: calc eval <expression> | calc serve")
		os.Exit(2)
	}
	ops.Register(add.Add{})
	switch os.Args[1] {
	case "eval":
		if len(os.Args) < 3 {
			os.Exit(2)
		}
		if err := run(os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		if err := http.ListenAndServe("localhost:8080", web.Handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		os.Exit(2)
	}
}

// run evaluates input, prints the result and records it in the history.
func run(input string) error {
	entries, done, err := history.Start(".calc_history")
	if err != nil {
		return err
	}
	v, evalErr := evaluate(input)
	if evalErr == nil {
		fmt.Println(v)
		entries <- history.Entry{Input: input, Result: v}
	}
	close(entries)
	if err := <-done; err != nil {
		return err
	}
	return evalErr
}

func evaluate(input string) (float64, error) {
	e, err := parse.Parse(input)
	if err != nil {
		return 0, err
	}
	return eval.Eval(e)
}
