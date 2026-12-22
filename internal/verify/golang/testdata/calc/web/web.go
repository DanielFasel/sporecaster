// Package web serves the calculator over HTTP.
package web

import (
	"fmt"
	"net/http"

	"example.com/calc/internal/eval"
	"example.com/calc/internal/parse"
)

// Handler returns the HTTP interface: GET /eval?q=<expression>.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /eval", func(w http.ResponseWriter, r *http.Request) {
		e, err := parse.Parse(r.URL.Query().Get("q"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		v, err := eval.Eval(e)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		fmt.Fprintln(w, v)
	})
	return mux
}
