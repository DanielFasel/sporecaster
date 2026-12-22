package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

//go:embed assets
var assets embed.FS

// Handler serves the page, the spore at /api/spore and the verify results at
// /api/verify. It writes nothing after it is built, so concurrent requests
// share no mutable state.
func Handler(s *spore.Spore, results []spore.Result) http.Handler {
	if results == nil {
		results = []spore.Result{} // an empty list in JSON, not null
	}
	mux := http.NewServeMux()

	mux.HandleFunc("/api/spore", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})

	mux.HandleFunc("/api/verify", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	static, _ := fs.Sub(assets, "assets")
	mux.Handle("/", http.FileServer(http.FS(static)))

	return mux
}
