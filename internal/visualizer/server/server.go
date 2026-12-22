package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"strings"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

//go:embed assets
var assets embed.FS

// Handler serves the page, the spore at /api/spore and the verify results at
// /api/verify, to requests addressed to this machine only. It writes nothing
// after it is built, so concurrent requests share no mutable state.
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

	return addressedToLoopback(mux)
}

// addressedToLoopback refuses a request whose Host is not this machine's
// loopback name or address. Listening on loopback keeps other machines out,
// but not a web page whose name an attacker re-points at 127.0.0.1 (DNS
// rebinding): the browser would send the page's own name, and get the
// project's structure back.
func addressedToLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		ip := net.ParseIP(host)
		if !strings.EqualFold(host, "localhost") && (ip == nil || !ip.IsLoopback()) {
			http.Error(w, "inspect answers only requests addressed to this machine", http.StatusMisdirectedRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}
