// Package visualizer serves the local web page inspect opens.
package visualizer

import (
	"fmt"
	"net"
	"net/http"

	"github.com/DanielFasel/sporecaster/internal/spore"
	vizserver "github.com/DanielFasel/sporecaster/internal/visualizer/server"
)

// Serve serves the page for s and results on addr, which must be a loopback
// address, and blocks until the server stops.
func Serve(s *spore.Spore, results []spore.Result, addr string) error {
	l, err := listenLoopback(addr)
	if err != nil {
		return err
	}
	return http.Serve(l, vizserver.Handler(s, results))
}

// listenLoopback listens on addr, and refuses unless the address it actually
// bound is a loopback one: the page shows a project's whole structure, and
// nothing outside this machine may reach it.
func listenLoopback(addr string) (net.Listener, error) {
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	if a, ok := l.Addr().(*net.TCPAddr); !ok || !a.IP.IsLoopback() {
		l.Close()
		return nil, fmt.Errorf("inspect serves on a loopback address only, not %s", l.Addr())
	}
	return l, nil
}
