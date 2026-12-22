// Package history appends every evaluated expression to a file, off the
// prompt's path, so a slow disk never delays an answer.
package history

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

// Entry is one evaluated expression.
type Entry struct {
	Input  string
	Result float64
}

// Start opens the history file at path and starts writeLoop. The caller sends
// entries and closes the channel when it has no more; done then delivers the
// first write error, or nil, once every entry is on disk.
func Start(path string) (chan<- Entry, <-chan error, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, fmt.Errorf("opening history: %w", err)
	}
	entries := make(chan Entry)
	done := make(chan error, 1)
	go writeLoop(f, entries, done)
	return entries, done, nil
}

func writeLoop(f *os.File, entries <-chan Entry, done chan<- error) {
	w := bufio.NewWriter(f)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	for {
		select {
		case e, ok := <-entries:
			if !ok {
				keep(w.Flush())
				keep(f.Close())
				done <- first
				close(done)
				return
			}
			_, err := fmt.Fprintf(w, "%s = %g\n", e.Input, e.Result)
			keep(err)
		case <-tick.C:
			keep(w.Flush())
		}
	}
}
